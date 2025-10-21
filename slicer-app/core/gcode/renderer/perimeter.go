// Этот файл предоставляет рендерер для периметров.

package renderer

import (
	"metaslicer.local/core/data"
	"metaslicer.local/core/gcode"
	"metaslicer.local/core/modifier"
)

// Perimeter - это рендерер, который генерирует G-code для атрибута "perimeters".
type Perimeter struct{}

func (p Perimeter) Init(model data.OptimizedModel) {}

func (p Perimeter) Render(b *gcode.Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error {
	perimeters, err := modifier.Perimeters(layer)
	if err != nil {
		return err
	}
	if perimeters == nil {
		return nil
	}

	for _, part := range perimeters {
		for insetNr := range part {
			// Печатаем внешний периметр как последний периметр
			if insetNr >= len(part)-1 {
				insetNr = 0
			} else {
				insetNr++
			}

			for _, insetParts := range part[insetNr] {
				if insetNr == 0 {
					b.AddComment("TYPE:WALL-OUTER")
					b.SetExtrudeSpeed(options.Print.OuterPerimeterSpeed)
				} else {
					b.AddComment("TYPE:WALL-INNER")
					b.SetExtrudeSpeed(options.Print.LayerSpeed)
				}

				for _, hole := range insetParts.Holes() {
					err := b.AddPolygon(layer, hole, z, false)
					if err != nil {
						return err
					}
				}

				err := b.AddPolygon(layer, insetParts.Outline(), z, false)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}
