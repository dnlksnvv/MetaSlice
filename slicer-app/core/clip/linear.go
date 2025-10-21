// Реализация базового линейного паттерна заполнения.

package clip

import (
	"errors"

	"metaslicer.local/core/data"

	clipper "metaslicer.local/clipper"
)

// linear реализует заполнение, состоящее из простых параллельных линий.
// Направление линий переключается для каждого слоя на 90°.
type linear struct {
	lineDistance data.Micrometer
	lineWidth    data.Micrometer
	degree       int
	min, max     data.MicroPoint
	rectlinear   bool
	zigZag       bool
}

// NewLinearPattern создает простой линейный паттерн заполнения из параллельных линий.
// Направление линий переключается для каждого слоя на 90°.
func NewLinearPattern(lineWidth data.Micrometer, lineDistance data.Micrometer, min data.MicroPoint, max data.MicroPoint, degree int, rectlinear bool, zigZag bool) Pattern {
	return linear{
		lineDistance: lineDistance,
		lineWidth:    lineWidth,
		degree:       degree,
		min:          min,
		max:          max,
		zigZag:       zigZag,
		rectlinear:   rectlinear,
	}
}

// Fill реализует интерфейс Pattern, используя простые линейные линии для заполнения.
func (p linear) Fill(layerNr int, part data.LayerPart) (data.Paths, error) {
	rotation := float64(p.degree)

	// Для прямолинейных паттернов заполнения поворачиваем каждый 2-й слой на 90 градусов.
	if p.rectlinear && layerNr%2 == 0 {
		rotation += 90
	}

	// Копируем отверстия и контур, так как оригинальная часть слоя не должна изменяться при повороте (срезы передаются по ссылке)
	var holes = data.Paths{}
	for _, points := range part.Holes() {
		var copied = make(data.Path, len(points))
		copy(copied, points)
		holes = append(holes, copied)
	}
	var outline = make(data.Path, len(part.Outline()))
	copy(outline, part.Outline())

	// Поворачиваем их
	outline.Rotate(rotation)
	holes.Rotate(rotation)

	// Создаем прямоугольник для максимального ограничивающего блока и поворачиваем его,
	// затем получаем min и max из повернутого ограничивающего прямоугольника.
	bounds := data.Path{
		p.min,
		data.NewMicroPoint(p.max.X(), p.min.Y()),
		p.max,
		data.NewMicroPoint(p.min.X(), p.max.Y()),
	}
	bounds.Rotate(rotation)
	min, max := bounds.Bounds()

	smallerLines := data.Micrometer(0)
	if p.zigZag {
		smallerLines = p.lineWidth
	}

	resultInfill, err := p.getInfill(min, max, clipperPath(outline), clipperPaths(holes), 0, smallerLines)
	if err != nil {
		return nil, err
	}

	result := p.sortInfill(microPaths(resultInfill, false), p.zigZag, data.NewBasicLayerPart(outline, holes))

	result.Rotate(-rotation)

	return result, nil
}

// sortInfill оптимизирует порядок линий заполнения.
func (p linear) sortInfill(unsorted data.Paths, zigZag bool, part data.LayerPart) data.Paths {
	if len(unsorted) == 0 {
		return unsorted
	}

	cl := NewClipper()

	// Сохраняем все отсортированные пути здесь.
	sorted := data.Paths{unsorted[0]}

	// Сохраняем количество уже сохраненных линий без дополнительных zigZag линий
	savedPointsNum := 1

	// Сохраняем уже использованные индексы.
	isUsed := make([]bool, len(unsorted))
	isUsed[0] = true

	// Сохраняем последний путь, чтобы знать, откуда продолжать.
	lastIndex := 0

	// Сохраняем, была ли первая(0) или вторая(1) точка из lastPath последней точкой.
	lastPoint := 0

	for savedPointsNum < len(unsorted) {
		point := unsorted[lastIndex][lastPoint]

		bestIndex := -1
		bestDiff := data.Micrometer(-1)

		// Получаем линию с ближайшей точкой (с той же стороны)
		for i, line := range unsorted {
			if isUsed[i] {
				continue
			}

			point2 := line[lastPoint]

			differenceVec := point.Sub(point2)
			if bestDiff == -1 || differenceVec.ShorterThanOrEqual(bestDiff) {
				bestIndex = i
				bestDiff = differenceVec.Size()
				continue
			}
		}

		if bestIndex > -1 {
			lastIndex = bestIndex

			if zigZag {
				p1 := sorted[len(sorted)-1][1]
				p2 := unsorted[lastIndex][1-lastPoint]

				if p1.Sub(p2).ShorterThanOrEqual(p.lineWidth + p.lineDistance*2) {

					connectionLine := []data.MicroPoint{p1, p2}

					isCrossing, ok := cl.IsCrossingPerimeter([]data.LayerPart{part}, connectionLine)

					if !ok {
						// TODO: вернуть ошибку
						panic("не удалось вычислить разницу между текущим слоем и движением без экструзии")
					}

					if !isCrossing {
						sorted = append(sorted, connectionLine)
					}
				}
			}

			sorted = append(sorted, unsorted[lastIndex])
			savedPointsNum++
			isUsed[bestIndex] = true
			lastPoint = 1 - lastPoint
		} else {
			// Сюда никогда не должно попадать
			panic("всегда должен быть bestIndex > -1")
		}

		if lastPoint == 1 {
			sorted[len(sorted)-1] = []data.MicroPoint{
				sorted[len(sorted)-1][1],
				sorted[len(sorted)-1][0],
			}
		}
	}

	return sorted
}

// getInfill заполняет полигон (с отверстиями)
func (p linear) getInfill(min data.MicroPoint, max data.MicroPoint, outline clipper.Path, holes clipper.Paths, overlap float32, smallerLines data.Micrometer) (clipper.Paths, error) {
	var result clipper.Paths

	// Обрезаем пути линиями используя пересечение
	exset := clipper.Paths{outline}

	co := clipper.NewClipperOffset()
	cl := clipper.NewClipper(clipper.IoNone)

	// Генерируем экс-сет для перекрытия (только если нужно)
	if overlap != 0 {
		co.AddPaths(exset, clipper.JtSquare, clipper.EtClosedPolygon)
		co.MiterLimit = 2
		exset = co.Execute(float64(-overlap))

		co.Clear()
		co.AddPaths(holes, clipper.JtSquare, clipper.EtClosedPolygon)
		co.MiterLimit = 2
		holes = co.Execute(float64(overlap))
	}

	// Обрезаем линии по контуру и отверстиям
	cl.AddPaths(exset, clipper.PtClip, true)
	cl.AddPaths(holes, clipper.PtClip, true)

	verticalLines := clipper.Paths{}
	numLine := 0
	// Генерируем вертикальные линии
	for x := min.X(); x <= max.X(); x += p.lineDistance {
		verticalLines = append(verticalLines, clipper.Path{
			&clipper.IntPoint{
				X: clipper.CInt(x),
				Y: clipper.CInt(max.Y()),
			},
			&clipper.IntPoint{
				X: clipper.CInt(x),
				Y: clipper.CInt(min.Y()),
			},
		})
		numLine++
	}

	cl.AddPaths(verticalLines, clipper.PtSubject, false)

	tree, ok := cl.Execute2(clipper.CtIntersection, clipper.PftEvenOdd, clipper.PftEvenOdd)
	if !ok {
		return nil, errors.New("ошибка getLinearFill")
	}

	for _, c := range tree.Childs() {
		if smallerLines != 0 {
			// Укорачиваем линии, если установлен smallerLines
			p1 := c.Contour()[0]
			p2 := c.Contour()[1]

			// Укорачиваем их на половину значения с каждой стороны
			// Делаем это только если линия больше значения smallerLines
			if p1.Y-clipper.CInt(smallerLines)/2 > p2.Y {
				p1.Y = p1.Y - clipper.CInt(smallerLines)/2
				p2.Y = p2.Y + clipper.CInt(smallerLines)/2
			}

			result = append(result, []*clipper.IntPoint{p1, p2})
		} else {
			result = append(result, c.Contour())
		}
	}

	return result, nil
}
