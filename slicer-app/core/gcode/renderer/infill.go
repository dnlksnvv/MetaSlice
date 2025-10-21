// Этот файл предоставляет рендерер для заполнения частей.

package renderer

import (
	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/gcode"
	"metaslicer.local/core/modifier"
)

// Infill - это рендерер, который может заполнять части, определенные атрибутом части слоя с определенным именем.
// Атрибут должен быть типа []data.LayerPart.
type Infill struct {
	// PatternSetup вызывается один раз при инициализации и устанавливает конкретный паттерн, который должен использовать этот рендерер заполнения.
	// Min и max определяют размеры модели (в направлении X и Y)
	PatternSetup func(min data.MicroPoint, max data.MicroPoint) clip.Pattern

	// AttrName - это имя атрибута, содержащего []data.LayerPart для заполнения.
	AttrName string

	// Comments - это список комментариев, которые будут добавлены перед каждым заполнением.
	Comments []string

	pattern clip.Pattern
}

func (i *Infill) Init(model data.OptimizedModel) {
	i.pattern = i.PatternSetup(model.Min().PointXY(), model.Max().PointXY())
}

func (i *Infill) Render(b *gcode.Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error {
	if i.pattern == nil {
		return nil
	}

	infillParts, err := modifier.PartsAttribute(layer, i.AttrName)
	if err != nil {
		return err
	}
	if infillParts == nil {
		return nil
	}

	for _, part := range infillParts {
		for _, c := range i.Comments {
			b.AddComment(c)
		}

		infill, err := i.pattern.Fill(layerNr, part)
		if err != nil {
			return err
		}
		for _, path := range infill {
			err := b.AddPolygon(layer, path, z, true)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
