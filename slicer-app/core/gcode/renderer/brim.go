// Этот файл предоставляет рендерер для линий брима, сгенерированных модификатором брима.
package renderer

import (
	"metaslicer.local/core/data"
	"metaslicer.local/core/gcode"
	"metaslicer.local/core/modifier"
)

// Brim просто рисует линии брима, сгенерированные модификатором брима.
type Brim struct{}

func (Brim) Init(model data.OptimizedModel) {}

func (Brim) Render(b *gcode.Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error {
	// Получаем данные брима.
	brim, err := modifier.Brim(layer)
	if err != nil {
		return err
	}
	if brim == nil {
		return nil
	}

	// Используем тип SKIRT, как это делает Cura. Это для поддержки просмотрщика G-code в Cura.
	b.AddComment("TYPE:SKIRT")

	err = nil
	brim.ForEach(func(part data.LayerPart, _, _, _ int) bool {
		err = b.AddPolygon(nil, part.Outline(), z, false)
		return err != nil
	})

	return err
}
