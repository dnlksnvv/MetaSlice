package modifier

import (
	"errors"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

type infillModifier struct {
	handler.Named
	options *data.Options
}

func (m infillModifier) Init(model data.OptimizedModel) {}

// NewInfillModifier рассчитывает области, которые нуждаются в заполнении, и передаёт их как атрибут "bottom" в слой.
func NewInfillModifier(options *data.Options) handler.LayerModifier {
	return &infillModifier{
		Named: handler.Named{
			Name: "Infill",
		},
		options: options,
	}
}

// BottomInfill извлекает атрибут "bottom" из слоя.
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращается заполнение.
func BottomInfill(layer data.PartitionedLayer) ([]data.LayerPart, error) {
	return PartsAttribute(layer, "bottom")
}

// TopInfill извлекает атрибут "top" из слоя.
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращается заполнение.
func TopInfill(layer data.PartitionedLayer) ([]data.LayerPart, error) {
	return PartsAttribute(layer, "top")
}

func (m infillModifier) Modify(layers []data.PartitionedLayer) error {
	for layerNr := range layers {
		overlappingPerimeters, err := OverlapPerimeters(layers[layerNr])
		if err != nil || overlappingPerimeters == nil {
			return err
		}

		perimeters, err := Perimeters(layers[layerNr])
		if err != nil || perimeters == nil {
			return err
		}

		var bottomInfill []data.LayerPart
		var topInfill []data.LayerPart

		c := clip.NewClipper()

		// Рассчитать нижние/верхние части для каждой внутренней части периметра.
		// Также учитывается настроенное количество верхних/нижних слоёв.
		for partNr, part := range perimeters {
			// для последнего (самого внутреннего) отступа каждой части
			for _, insetPart := range part[len(part)-1] {
				var bottomInfillParts, topInfillParts []data.LayerPart
				// 1. Рассчитать область, которая нуждается в полном заполнении для верхних и нижних слоёв

				// TODO: возможно, объединить эти два цикла в одну функцию?
				// рассчитать разность со слоями ниже.
				for i := 0; i < m.options.Print.NumberBottomLayers; i++ {
					var parts []data.LayerPart
					if layerNr-i == 0 {
						// если это первый слой, используем весь слой
						parts = []data.LayerPart{insetPart}
					} else if i > layerNr {
						// если мы ниже слоя 0, останавливаем расчёт
						break
					} else {
						// иначе рассчитать разность и использовать её
						parts, err = partDifference(insetPart, layers[layerNr-1-i])
						if err != nil {
							return err
						}
					}

					// объединить части при необходимости
					if len(bottomInfillParts) == 0 {
						bottomInfillParts = parts
					} else {
						var ok bool
						bottomInfillParts, ok = c.Union(bottomInfillParts, parts)
						if !ok {
							return errors.New("не удалось объединить нижние части")
						}
					}
				}

				// рассчитать разность со слоями выше
				for i := 0; i < m.options.Print.NumberTopLayers; i++ {
					var parts []data.LayerPart
					if layerNr+i == len(layers)-1 {
						// если это последний слой, используем весь слой
						parts = []data.LayerPart{insetPart}
					} else if layerNr+1+i >= len(layers) {
						// если мы выше верхнего слоя, останавливаем расчёт
						break
					} else {
						// иначе рассчитать разность и использовать её
						parts, err = partDifference(insetPart, layers[layerNr+1+i])
						if err != nil {
							return err
						}
					}

					// объединить части при необходимости
					if len(topInfillParts) == 0 {
						topInfillParts = parts
					} else {
						var ok bool
						topInfillParts, ok = c.Union(topInfillParts, parts)
						if !ok {
							return errors.New("не удалось объединить верхние части")
						}
					}
				}

				// 2. Вынести область, которая нуждается в заполнении, для генерации внутреннего перекрытия верхнего и нижнего слоя.
				fullOverlapPercentage := m.options.Print.InfillOverlapPercent + m.options.Print.AdditionalInternalInfillOverlapPercent
				var internalOverlappingBottomParts, internalOverlappingTopParts []data.LayerPart
				for _, bottomPart := range bottomInfillParts {
					overlappingParts, err := calculateOverlapPerimeter(bottomPart, fullOverlapPercentage, m.options.Printer.ExtrusionWidth)
					if err != nil {
						return err
					}

					internalOverlappingBottomParts = append(internalOverlappingBottomParts, overlappingParts...)
				}

				for _, topPart := range topInfillParts {
					overlappingParts, err := calculateOverlapPerimeter(topPart, fullOverlapPercentage, m.options.Printer.ExtrusionWidth)
					if err != nil {
						return err
					}

					internalOverlappingTopParts = append(internalOverlappingTopParts, overlappingParts...)
				}

				// 3. Обрезать результирующие области по перекрывающимся периметрам.
				if internalOverlappingBottomParts != nil {
					clippedParts, ok := c.Intersection(internalOverlappingBottomParts, overlappingPerimeters[partNr])
					if !ok {
						return errors.New("ошибка при пересечении областей заполнения перекрывающейся границей")
					}

					u, ok := c.Union(bottomInfill, clippedParts)
					if !ok {
						return errors.New("ошибка при расчёте объединения нового заполнения с уже существующим")
					}
					bottomInfill = u
				}

				if internalOverlappingTopParts != nil {
					clippedParts, ok := c.Intersection(internalOverlappingTopParts, overlappingPerimeters[partNr])
					if !ok {
						return errors.New("ошибка при пересечении областей заполнения перекрывающейся границей")
					}
					u, ok := c.Union(topInfill, clippedParts)
					if !ok {
						return errors.New("ошибка при расчёте объединения нового заполнения с уже существующим")
					}
					topInfill = u
				}
			}
		}

		if len(topInfill) > 0 && len(bottomInfill) > 0 {
			diff, ok := c.Difference(topInfill, bottomInfill)
			if !ok {
				return errors.New("ошибка при расчёте разности нового верхнего заполнения с нижним заполнением для избежания дубликатов")
			}
			topInfill = diff
		}

		newLayer := newExtendedLayer(layers[layerNr])
		if len(bottomInfill) > 0 {
			newLayer.attributes["bottom"] = bottomInfill
		}
		if len(topInfill) > 0 {
			newLayer.attributes["top"] = topInfill
		}

		layers[layerNr] = newLayer

	}

	return nil
}
