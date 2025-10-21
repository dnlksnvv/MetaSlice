// Package slicer реализует алгоритм нарезки 3D модели на 2D слои.
//
// Принцип работы:
// Для каждой грани (всегда треугольник) сначала определяется минимальная и максимальная высота (z),
// затем грань нарезается на каждой необходимой высоте слоя (с учетом возможной разной толщины первого слоя).
// Сначала определяется, какая из трех точек находится ниже или выше текущей высоты z, и на основе этого
// вызывается функция SliceFace, которая возвращает сегмент - одну линию (2 точки), представляющую срез треугольника
// на текущей высоте.
// Сегменты сохраняются для каждого слоя.
// В конце проходим по всем сгенерированным слоям и:
// - создаем полигоны из сегментов (см. документацию метода makePolygons)
// - генерируем части слоя из полигонов. Это означает группировку и расчет того, какие полигоны
//   представляют собой отверстия в других полигонах.

package slicer

import (
	"fmt"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

type slicer struct {
	options *data.Options
}

// NewSlicer создаёт встроенную реализацию слайсера.
func NewSlicer(options *data.Options) handler.ModelSlicer {
	return &slicer{options: options}
}

func (s slicer) Slice(m data.OptimizedModel) ([]data.PartitionedLayer, error) {
	layerCount := (m.Size().Z()-s.options.Print.InitialLayerThickness)/s.options.Print.LayerThickness + 1

	layers := make([]*layer, layerCount)

	for i := 0; i < m.FaceCount(); i++ {
		points := m.Face(i).Points()
		minZ := points[0].Z()
		maxZ := points[0].Z()

		if points[1].Z() < minZ {
			minZ = points[1].Z()
		}
		if points[2].Z() < minZ {
			minZ = points[2].Z()
		}

		if points[1].Z() > maxZ {
			maxZ = points[1].Z()
		}
		if points[2].Z() > maxZ {
			maxZ = points[2].Z()
		}

		// для каждого номера слоя
		for layerNr := int((minZ - s.options.Print.InitialLayerThickness) / s.options.Print.LayerThickness); data.Micrometer(layerNr) <= (maxZ-s.options.Print.InitialLayerThickness)/s.options.Print.LayerThickness; layerNr++ {
			z := data.Micrometer(layerNr)*s.options.Print.LayerThickness + s.options.Print.InitialLayerThickness
			if z < minZ {
				continue
			}
			if layerNr < 0 {
				continue
			}

			if layers[layerNr] == nil {
				layers[layerNr] = newLayer(layerNr, s.options)
			}

			layer := layers[layerNr]

			var seg *segment
			switch {
			// только p0 находится ниже z
			case points[0].Z() < z && points[1].Z() >= z && points[2].Z() >= z:
				seg = SliceFace(z, points[0], points[2], points[1])
			// только p1 и p2 находятся ниже z
			case points[0].Z() > z && points[1].Z() < z && points[2].Z() < z:
				seg = SliceFace(z, points[0], points[1], points[2])

			// только p1 находится ниже z
			case points[1].Z() < z && points[0].Z() >= z && points[2].Z() >= z:
				seg = SliceFace(z, points[1], points[0], points[2])
			// только p0 и p2 находятся ниже z
			case points[1].Z() > z && points[0].Z() < z && points[2].Z() < z:
				seg = SliceFace(z, points[1], points[2], points[0])

			// только p2 находится ниже z
			case points[2].Z() < z && points[1].Z() >= z && points[0].Z() >= z:
				seg = SliceFace(z, points[2], points[1], points[0])

			// только p1 и p0 находятся ниже z
			case points[2].Z() > z && points[1].Z() < z && points[0].Z() < z:
				seg = SliceFace(z, points[2], points[0], points[1])
			default:
				// не все случаи создают сегмент, потому что
				// точка грани может создать только точку
				// и если все пути ниже или выше, грань не нужно создавать
				continue
			}

			layer.faceToSegmentIndex[i] = len(layer.segments)
			seg.faceIndex = i
			seg.addedToPolygon = false
			layer.segments = append(layer.segments, seg)
		}
	}

	retLayers := make([]data.PartitionedLayer, len(layers))
	c := clip.NewClipper()

	for i, layer := range layers {
		layer.makePolygons(m, s.options.Slicing.JoinPolygonSnapDistance, s.options.Slicing.FinishPolygonSnapDistance)
		lp, ok := c.GenerateLayerParts(layer)

		if !ok {
			return nil, fmt.Errorf("разделение не удалось на слое %v", i)
		}

		retLayers[i] = lp
	}

	return retLayers, nil
}
