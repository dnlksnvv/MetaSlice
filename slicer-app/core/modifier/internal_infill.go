package modifier

import (
	"errors"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

type internalInfillModifier struct {
	handler.Named
	options *data.Options
}

func (m internalInfillModifier) Init(model data.OptimizedModel) {}

// NewInternalInfillModifier рассчитывает области, которые нуждаются в заполнении, и передаёт их как атрибут "bottom" в слой.
func NewInternalInfillModifier(options *data.Options) handler.LayerModifier {
	return &internalInfillModifier{
		Named: handler.Named{
			Name: "InternalInfill",
		},
		options: options,
	}
}

func (m internalInfillModifier) Modify(layers []data.PartitionedLayer) error {
	for layerNr := range layers {
		overlappingPerimeters, err := OverlapPerimeters(layers[layerNr])
		if err != nil || overlappingPerimeters == nil {
			return err
		}

		bottomInfill, err := BottomInfill(layers[layerNr])
		if err != nil {
			return err
		}

		topInfill, err := TopInfill(layers[layerNr])
		if err != nil {
			return err
		}

		var internalInfill []data.LayerPart

		c := clip.NewClipper()

		// рассчитать нижние части для каждой внутренней части периметра
		for _, overlappingPart := range overlappingPerimeters {
			// Рассчитать разность между перекрывающимися периметрами и финальными верхними/нижними заполнениями
			// для получения областей внутреннего заполнения.

			// если нет заполнения, просто игнорируем генерацию
			if m.options.Print.InfillPercent == 0 {
				continue
			}

			// расчёт разности не удастся, если оба равны nil, поэтому просто игнорируем это
			if overlappingPart == nil && bottomInfill == nil && topInfill == nil {
				continue
			}

			parts, ok := c.Difference(overlappingPart, append(bottomInfill, topInfill...))
			if !ok {
				return errors.New("ошибка при расчёте разности между максимальной перекрывающейся границей и нижним заполнением")
			}

			internalInfill = append(internalInfill, parts...)
		}

		newLayer := newExtendedLayer(layers[layerNr])
		if len(internalInfill) > 0 {
			newLayer.attributes["infill"] = internalInfill
		}
	}

	return nil
}

func partDifference(part data.LayerPart, layerToRemove data.PartitionedLayer) ([]data.LayerPart, error) {
	var toClip []data.LayerPart

	for _, otherPart := range layerToRemove.LayerParts() {
		toClip = append(toClip, otherPart)
	}

	c := clip.NewClipper()

	diff, ok := c.Difference([]data.LayerPart{part}, toClip)
	if !ok {
		return nil, errors.New("ошибка при расчёте разности части и слоя")
	}

	return diff, nil
}
