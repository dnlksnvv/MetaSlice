// Этот файл предоставляет рендерер для юбки (skirt).

package renderer

import (
	"errors"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/gcode"
	"metaslicer.local/core/modifier"
)

// Skirt генерирует линии юбки.
// Юбка - это в основном окружение объекта на некотором расстоянии.
// Используется для подготовки сопла.
// Юбка генерируется путем создания оболочки вокруг всего (включая поддержки и брим)
// и затем экс-сета на заданное расстояние.
// 2D оболочка - это в основном одна линия, окружающая всё.
// (htps://spolearninglab.com/curriculum/lessonPlans/hacking/resources/software/3d/openscad/openscad_hull.html)
type Skirt struct{}

func (Skirt) Init(model data.OptimizedModel) {}

func (Skirt) Render(b *gcode.Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error {
	if options.Print.BrimSkirt.SkirtCount == 0 {
		return nil
	}

	if layerNr == 0 {
		// Получаем периметры и поддержки для создания оболочки (линии вокруг всего) на их основе.
		perimeters, err := modifier.Perimeters(layer)
		if err != nil {
			return err
		}

		support, err := modifier.FullSupport(layer)
		if err != nil {
			return err
		}
		if support == nil && perimeters == nil {
			return nil
		}

		// Расстояние юбки + (1/2 ширины экструзии стороны модели + 1/2 ширины экструзии самой внутренней линии брима) + ширина брима
		// это расстояние между периметром (или бримом) и юбкой.
		distance := options.Print.BrimSkirt.SkirtDistance.ToMicrometer() + (options.Printer.ExtrusionWidth * data.Micrometer(options.Print.BrimSkirt.BrimCount)) + options.Printer.ExtrusionWidth

		// Рисуем юбку.
		c := clip.NewClipper()
		// Генерируем оболочку вокруг всего.
		hull, ok := c.Hull(append(support, perimeters.ToOneDimension()...))
		if !ok {
			return errors.New("не удалось создать оболочку вокруг всех периметров для создания юбки")
		}

		// Генерируем все линии юбки путем экс-сета оболочки.
		skirt := c.Inset(data.NewBasicLayerPart(hull, nil), -options.Printer.ExtrusionWidth, options.Print.BrimSkirt.SkirtCount, distance)

		b.AddComment("TYPE:SKIRT")

		for _, wall := range skirt {
			for _, loopPart := range wall {
				// Поскольку мы используем оболочку вокруг всего объекта, не должно быть столкновений с моделью -> currentLayer = nil
				err := b.AddPolygon(nil, loopPart.Outline(), z, false)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}
