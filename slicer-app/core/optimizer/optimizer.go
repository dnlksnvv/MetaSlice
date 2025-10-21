// Package optimizer содержит встроенный оптимизатор модели.
//
// Принцип работы:
// Оптимизатор создает data.OptimizedModel.
// Эта модель содержит не только саму модель, но и дополнительные данные для каждой грани и точки.
// Каждая грань знает, какие грани соприкасаются с ней и какие точки она использует.
// (Соприкасающиеся грани всегда используют две точки другой грани.)
// Также каждая точка знает, к каким граням она принадлежит.
//
// Эта информация используется на следующих шагах для нарезки модели.
//
// Помимо создания data.OptimizedModel, оптимизатор исправляет некоторые ошибки модели, которые мешали бы печати.
// 1. Исправление малых отверстий:
//    Для этого очень похожие точки объединяются, чтобы закрыть малые отверстия.
//    Это делается путем вычисления хеш-значения, которое (в большинстве случаев) одинаково для близких точек.
// 2. Удаление дубликатов:
//    Это просто выполняется путем прохода по всем граням и проверки, есть ли грани с одинаковыми точками.
//
// В конце выводится количество открытых граней (грани, у которых нет соприкасающейся грани с одной стороны -> ошибка).
// Также вся модель перемещается на финальное место на рабочем столе.

package optimizer

import (
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

type optimizer struct {
	options *data.Options
}

// NewOptimizer предоставляет оптимизатор модели
func NewOptimizer(options *data.Options) handler.ModelOptimizer {
	return &optimizer{
		options: options,
	}
}

// pointHash используется как тип для расчёта хеша похожих точек.
type pointHash uint

func (o optimizer) Optimize(m data.Model) (data.OptimizedModel, error) {
	om := &optimizedModel{}

	// карта одинаковых граней, сгруппированных по их рассчитанному хешу
	indices := make(map[pointHash][]int, 0)

FacesLoop:
	for i := 0; i < m.FaceCount(); i++ {
		face := m.Face(i)

		optimizedFace := optimizedFace{
			indices:  [3]int{},
			touching: [3]int{},
			model:    om,
		}
		for j := 0; j < 3; j++ {
			currentPoint := face.Points()[j]
			// создать хеш для позиции
			// точки, которые находятся в пределах meldDistance, попадают в одну категорию карты индексов
			meldDistanceHash := pointHash(o.options.Slicing.MeldDistance)
			hash := ((pointHash(currentPoint.X()) + meldDistanceHash/2) / meldDistanceHash) ^
				(((pointHash(currentPoint.Y()) + meldDistanceHash/2) / meldDistanceHash) << 10) ^
				(((pointHash(currentPoint.Z()) + meldDistanceHash/2) / meldDistanceHash) << 20)
			var idx int
			add := true

			// для каждого индекса позиции с этим хешем
			// проверить, меньше ли (или равно) разность между ним и currentPoint
			// чем текущая тестируемая позиция
			for _, index := range indices[hash] {
				differenceVec := om.points[index].pos.Sub(currentPoint)
				if differenceVec.ShorterThanOrEqual(o.options.Slicing.MeldDistance) {
					// если верно для любой из точек с тем же хешем,
					// не добавлять текущую позицию в карту индексов
					// но сохранить индексы уже существующего дубликата
					idx = index
					add = false
					break
				}
			}
			if add {
				// добавить новые индексы позиции в индексы
				indices[hash] = append(indices[hash], len(om.points))
				idx = len(om.points)
				om.points = append(om.points, point{
					pos: currentPoint,
				})
			}

			optimizedFace.indices[j] = idx
		}

		// игнорировать поиск дубликатов для граней
		// которые имеют две вершины в одном месте
		if optimizedFace.indices[0] == optimizedFace.indices[1] ||
			optimizedFace.indices[0] == optimizedFace.indices[2] ||
			optimizedFace.indices[1] == optimizedFace.indices[2] {
			continue
		}

		// проверить, есть ли грань с точно такими же точками
		for _, faceIndex0 := range om.points[optimizedFace.indices[0]].faceIndices {
			for _, faceIndex1 := range om.points[optimizedFace.indices[1]].faceIndices {
				for _, faceIndex2 := range om.points[optimizedFace.indices[2]].faceIndices {
					if faceIndex0 == faceIndex1 &&
						faceIndex0 == faceIndex2 {
						// нет необходимости идти дальше
						continue FacesLoop
					}
				}
			}
		}

		// если код дошёл до этого места, дубликат не обнаружен
		om.points[optimizedFace.indices[0]].faceIndices = append(om.points[optimizedFace.indices[0]].faceIndices, len(om.faces))
		om.points[optimizedFace.indices[1]].faceIndices = append(om.points[optimizedFace.indices[1]].faceIndices, len(om.faces))
		om.points[optimizedFace.indices[2]].faceIndices = append(om.points[optimizedFace.indices[2]].faceIndices, len(om.faces))

		optimizedFace.index = len(om.faces)
		om.faces = append(om.faces, optimizedFace)
	}

	// подсчитать открытые грани
	openFaces := 0
	for i, face := range om.faces {
		face.touching = [3]int{
			om.getFaceIdxWithPoints(face.indices[0], face.indices[1], i),
			om.getFaceIdxWithPoints(face.indices[1], face.indices[2], i),
			om.getFaceIdxWithPoints(face.indices[2], face.indices[0], i),
		}

		if face.touching[0] == -1 {
			openFaces++
		}

		if face.touching[1] == -1 {
			openFaces++
		}

		if face.touching[2] == -1 {
			openFaces++
		}

		om.faces[i] = face
	}

	o.options.MetaSlicer.Logger.Printf("Количество открытых граней: %v\n", openFaces)

	min := m.Min()
	max := m.Max()
	// Перемещение точек согласно значению центра
	vectorOffset := data.NewMicroVec3((min.X()+max.X())/2, (min.Y()+max.Y())/2, min.Z())
	vectorOffset = vectorOffset.Sub(o.options.Printer.Center)
	for i, point := range om.points {
		om.points[i].pos = point.pos.Sub(vectorOffset)
	}

	om.modelSize = max.Sub(min)

	return om, nil
}
