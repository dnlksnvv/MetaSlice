package slicer

import (
	"metaslicer.local/core/data"
)

type layer struct {
	options            *data.Options
	segments           []*segment
	faceToSegmentIndex map[int]int
	polygons           data.Paths
	closed             []bool
	number             int
}

func newLayer(number int, options *data.Options) *layer {
	return &layer{
		options:            options,
		faceToSegmentIndex: map[int]int{},
		number:             number,
	}
}

func (l *layer) Polygons() data.Paths {
	return l.polygons
}

// makePolygons отвечает за создание полигонов из списка свободных сегментов, полученных при нарезке граней.
// Для этого он проходит по всем сегментам (которые ещё не являются частью полигона), а затем пытается построить весь полигон
// путём итерации по всем соприкасающимся граням грани, из которой происходит сегмент. Если сегмент найден, то же самое
// делается и для этого сегмента. Это продолжается до тех пор, пока полигон не будет полностью закрыт или все сегменты не будут проверены.
// Он учитывает настроенное MeldDistance и просто "приклеивает" очень близкие сегменты вместе. Это может исправить маленькие отверстия.
//
// После создания всех полигонов часто остаются незакрытые.
//   - Некоторые из них можно соединить в один большой полигон. (Таким образом, каждый незавершённый является небольшой частью полного полигона)
//     В этом случае они просто соединяются вместе. Он всегда приклеивает ближайшие подходящие полигоны.
//     Если полный полигон может быть завершён после этого, он закрывается.
//   - Некоторые полигоны уже почти завершены (начальная и конечная точки находятся рядом). Они просто закрываются.
//
// Если всё ещё есть незакрытые полигоны, просто удалить их. Также удалить очень маленькие полигоны.
func (l *layer) makePolygons(om data.OptimizedModel, joinPolygonSnapDistance, finishPolygonSnapDistance data.Micrometer) {
	// попытаться для каждого сегмента сгенерировать полигон среза с другими сегментами
	// если сегмент ещё не назначен другому полигону среза
	for startSegmentIndex := range l.segments {
		if l.segments[startSegmentIndex].addedToPolygon {
			continue
		}

		var polygon = data.Path{}
		polygon = append(polygon, l.segments[startSegmentIndex].start)

		currentSegmentIndex := startSegmentIndex
		var canClose bool

		for {
			canClose = false
			l.segments[currentSegmentIndex].addedToPolygon = true
			p0 := l.segments[currentSegmentIndex].end
			polygon = append(polygon, p0)

			nextIndex := -1
			// получить всю грань для индекса
			face := om.OptimizedFace(l.segments[currentSegmentIndex].faceIndex)

			// Для каждой соприкасающейся грани текущей грани
			// проверить, находится ли соприкасающаяся грань в этом слое.
			// Затем рассчитать разность между текущей конечной точкой (p0)
			// и начальными точками сегментов соприкасающихся граней.
			// если она ниже порога
			// * проверить, является ли это тем же сегментом, что и начальный сегмент этого раунда
			//   -> закрыть его, так как полигон среза завершён
			// * если сегмент уже добавлен, просто продолжить
			// затем установить следующий индекс в соприкасающийся сегмент
			for _, touchingFaceIndex := range face.TouchingFaceIndices() {
				touchingSegmentIndex, ok := l.faceToSegmentIndex[touchingFaceIndex]
				if touchingFaceIndex > -1 && ok {
					p1 := l.segments[touchingSegmentIndex].start
					diff := p0.Sub(p1)

					if diff.ShorterThanOrEqual(l.options.Slicing.MeldDistance) {
						if touchingSegmentIndex == startSegmentIndex {
							canClose = true
						}
						if l.segments[touchingSegmentIndex].addedToPolygon {
							continue
						}
						nextIndex = touchingSegmentIndex
					}
				}
			}

			if nextIndex == -1 {
				break
			}

			currentSegmentIndex = nextIndex
		}

		l.polygons = append(l.polygons, polygon)
		l.closed = append(l.closed, canClose)
	}

	// Соединить полигоны, которые ещё не закрыты.
	// Поскольку модели не всегда являются идеальными многообразиями, нам нужно соединить
	// некоторые вещи, чтобы получить правильные полигоны.
RerunConnectPolygons:
	for i, polygon := range l.polygons {
		if polygon == nil || l.closed[i] {
			continue
		}

		best := -1
		bestScore := joinPolygonSnapDistance + 1
		for j, polygon2 := range l.polygons {
			if polygon2 == nil || l.closed[j] || i == j {
				continue
			}

			// проверить расстояние последней точки от первого незавершённого полигона среза
			// с первой точкой второго незавершённого полигона среза
			diff := polygon[len(polygon)-1].Sub(polygon2[0])
			if diff.ShorterThanOrEqual(joinPolygonSnapDistance) {
				score := diff.Size() - data.Micrometer(len(polygon2)*10)
				if score < bestScore {
					best = j
					bestScore = score
				}
			}
		}

		// если найден подходящий полигон среза, соединить их
		if best > -1 {
			for _, aPointFromBest := range l.polygons[best] {
				l.polygons[i] = append(l.polygons[i], aPointFromBest)
			}

			// закрыть полигон среза, если начало и конец теперь помещаются в пределах расстояния приклеивания
			if l.polygons[i].IsAlmostFinished(joinPolygonSnapDistance) {
				l.removeLastPoint(i)
				l.closed[i] = true
			}

			// стереть объединённый полигон среза
			l.polygons[best] = nil
			// перезапустить поиск
			goto RerunConnectPolygons
		}
	}

	// завершить или удалить всё ещё открытые полигоны
	var clearedPolygons data.Paths
	for i, poly := range l.polygons {
		if poly == nil {
			continue
		}

		// проверить, почти ли завершён полигон среза
		// если да, просто завершить его
		if poly.IsAlmostFinished(finishPolygonSnapDistance) {
			l.removeLastPoint(i)
			l.closed[i] = true
		}

		// удалить крошечные полигоны или незакрытые полигоны
		length := data.Micrometer(0)
		for n, point := range poly {
			// игнорировать первую точку
			if n == 0 {
				continue
			}

			length += point.Sub(poly[n-1]).Size()
			if l.closed[i] && length > finishPolygonSnapDistance {
				break
			}
		}

		// удалить уже очищенные полигоны и отфильтровать также незакрытые / слишком маленькие
		if l.polygons[i] != nil && length > finishPolygonSnapDistance && l.closed[i] {
			clearedPolygons = append(clearedPolygons, l.polygons[i])
		}
	}

	l.polygons = clearedPolygons
}

func (l *layer) removeLastPoint(polyIndex int) {
	l.polygons[polyIndex] = l.polygons[polyIndex][:len(l.polygons[polyIndex])]
}
