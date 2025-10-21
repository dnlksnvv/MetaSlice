package modifier

import (
	"fmt"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

type brimModifier struct {
	handler.Named
	options *data.Options
}

func (m brimModifier) Init(model data.OptimizedModel) {}

// NewBrimModifier генерирует линии brim.
// Brim - это по сути окружение объектов на первом слое
// несколькими линиями, которые непосредственно контактируют с периметрами объекта.
// Это может улучшить адгезию к платформе сборки.
// Он генерируется путём выноса самого внешнего периметра, и результат устанавливается
// как атрибут "brim" для слоя.
// Дополнительно генерируется атрибут "outerBrim" для упрощения
// обрезки другими модификаторами и рендерерами с brim для избежания перекрытий.
// "outerBrim" содержит только контур brim (учитывая также ширину линии).
func NewBrimModifier(options *data.Options) handler.LayerModifier {
	return &brimModifier{
		Named: handler.Named{
			Name: "Brim",
		},
		options: options,
	}
}

// Brim извлекает атрибут "brim" из слоя.
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращается infill.
func Brim(layer data.PartitionedLayer) (clip.OffsetResult, error) {
	if attr, ok := layer.Attributes()["brim"]; ok {
		parts, ok := attr.(clip.OffsetResult)
		if !ok {
			return nil, fmt.Errorf("атрибут 'brim' имеет неправильный тип данных")
		}

		return parts, nil
	}

	return nil, nil
}

// BrimOuterDimension извлекает атрибут "outerBrim" из слоя.
// Этот атрибут описывает точные внешние размеры brim.
// Может быть обрезан от других частей для избежания перекрытий с brim.
//
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращается infill.
func BrimOuterDimension(layer data.PartitionedLayer) ([]data.LayerPart, error) {
	if attr, ok := layer.Attributes()["outerBrim"]; ok {
		parts, ok := attr.([]data.LayerPart)
		if !ok {
			return nil, fmt.Errorf("атрибут 'outerbrim' имеет неправильный тип данных")
		}

		return parts, nil
	}

	return nil, nil
}

func (m brimModifier) Modify(layers []data.PartitionedLayer) error {
	if m.options.Print.BrimSkirt.BrimCount == 0 {
		return nil
	}

	layer := layers[0]

	// Получить периметры для основы brim.
	perimeters, err := Perimeters(layer)
	if err != nil {
		return err
	}
	if perimeters == nil {
		return nil
	}

	// Извлечь внешние периметры всех периметров.
	var allOuterPerimeters []data.LayerPart

	for _, part := range perimeters {
		for _, wall := range part {
			if len(wall) > 0 {
				// wall[0] - это внешний периметр
				allOuterPerimeters = append(allOuterPerimeters, wall[0])
			}
		}
	}

	cl := clip.NewClipper()

	// Получить полигоны верхнего уровня, т.е. полигоны, которые не находятся внутри других.
	topLevelPerimeters, _ := cl.TopLevelPolygons(allOuterPerimeters)
	allOuterPerimeters = nil
	for _, p := range topLevelPerimeters {
		allOuterPerimeters = append(allOuterPerimeters, data.NewBasicLayerPart(p, nil))
	}

	if allOuterPerimeters == nil {
		// Нет необходимости идти дальше и предотвращать сбой объединения.
		return nil
	}

	// Сгенерировать brim.
	brim := cl.InsetLayer(allOuterPerimeters, -m.options.Printer.ExtrusionWidth, m.options.Print.BrimSkirt.BrimCount, m.options.Printer.ExtrusionWidth)

	// Теперь нужно сгенерировать внешние границы brim (например, внешняя линия brim + половина ширины линии)
	// Это нужно для поддержки, чтобы удалить поддержку в местах, где находится brim.
	var outerBrimLines []data.LayerPart
	// Для этого сначала получаем только самые внешние линии brim.
	for _, part := range brim {
		if len(part) == 0 {
			continue
		}
		for _, insetPart := range part[len(part)-1] {
			outerBrimLines = append(outerBrimLines, insetPart)
		}
	}

	// Затем внешние линии brim выносятся так, чтобы результат соответствовал точным размерам с учётом ширины экструзии.
	outerBrim := cl.InsetLayer(outerBrimLines, -m.options.Printer.ExtrusionWidth, 1, m.options.Printer.ExtrusionWidth/2).ToOneDimension()

	newLayer := newExtendedLayer(layers[0])
	if len(brim) > 0 {
		newLayer.attributes["brim"] = append(brim)
	}

	if len(outerBrim) > 0 {
		newLayer.attributes["outerBrim"] = outerBrim
	}

	layers[0] = newLayer

	return nil
}
