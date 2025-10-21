package modifier

import (
	"errors"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

type perimeterModifier struct {
	handler.Named
	options *data.Options
}

// NewPerimeterModifier создаёт модификатор, который рассчитывает все периметры (стенки)
//
// Периметры сохраняются как атрибут в LayerPart.
func NewPerimeterModifier(options *data.Options) handler.LayerModifier {
	return &perimeterModifier{
		Named: handler.Named{
			Name: "Perimeter",
		},
		options: options,
	}
}

// OverlapPerimeters извлекает атрибут "overlapPerimeters" из слоя.
// Если тип неверный, возвращается ошибка.
// Если атрибут не существует, возвращается (nil, nil).
// Если существует, периметры возвращаются как [part][insetParts]data.LayerPart.
func OverlapPerimeters(layer data.PartitionedLayer) ([][]data.LayerPart, error) {
	if attr, ok := layer.Attributes()["overlapPerimeters"]; ok {
		overlappingPerimeters, ok := attr.([][]data.LayerPart)
		if !ok {
			return nil, errors.New("атрибут overlapPerimeters имеет неправильный тип данных")
		}

		return overlappingPerimeters, nil
	}

	return nil, nil
}

// Perimeters извлекает атрибут "perimeters" из слоя.
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращаются периметры.
func Perimeters(layer data.PartitionedLayer) (clip.OffsetResult, error) {
	if attr, ok := layer.Attributes()["perimeters"]; ok {
		perimeters, ok := attr.(clip.OffsetResult)
		if !ok {
			return nil, errors.New("атрибут perimeters имеет неправильный тип данных")
		}

		return perimeters, nil
	}

	return nil, nil
}

func (m perimeterModifier) Init(_ data.OptimizedModel) {}

func (m perimeterModifier) Modify(layers []data.PartitionedLayer) error {
	for layerNr := range layers {
		// Сгенерировать периметры.
		c := clip.NewClipper()
		insetParts := c.InsetLayer(layers[layerNr].LayerParts(), m.options.Printer.ExtrusionWidth, m.options.Print.InsetCount, -m.options.Printer.ExtrusionWidth/2)

		// Также сгенерировать перекрывающийся периметр, который помогает с расчётом заполнения.
		// Он получается из самых внутренних периметров и смещается на опцию options.Print.InfillOverlapPercent.

		var overlapPerimeter [][]data.LayerPart

		for partNr, part := range insetParts {
			if len(overlapPerimeter) >= partNr {
				overlapPerimeter = append(overlapPerimeter, nil)
			}

			// Использовать только самый внутренний периметр.
			for _, insetPart := range part[len(part)-1] {

				maxOverlapBorder, err := calculateOverlapPerimeter(insetPart, m.options.Print.InfillOverlapPercent, m.options.Printer.ExtrusionWidth)
				if err != nil {
					return err
				}
				overlapPerimeter[partNr] = append(overlapPerimeter[partNr], maxOverlapBorder...)
			}
		}

		newLayer := newExtendedLayer(layers[layerNr])
		newLayer.attributes["perimeters"] = insetParts
		newLayer.attributes["overlapPerimeters"] = overlapPerimeter
		layers[layerNr] = newLayer
	}

	return nil
}

// calculateOverlapPerimeter вспомогательная функция для расчёта перекрывающегося периметра из части слоя.
func calculateOverlapPerimeter(part data.LayerPart, overlapPercent int, extrusionWidth data.Micrometer) ([]data.LayerPart, error) {
	perimeterOverlap := data.Micrometer(float32(extrusionWidth) * (100.0 - float32(overlapPercent)) / 100.0)

	if perimeterOverlap != 0 {
		c := clip.NewClipper()
		// Поскольку мы используем только один отступ, просто возвращаем индекс 0.
		return c.Inset(part, perimeterOverlap, 1, -perimeterOverlap/2)[0], nil
	} else {
		// Если перекрытие не нужно, просто возвращаем входную часть.
		return []data.LayerPart{part}, nil
	}
}
