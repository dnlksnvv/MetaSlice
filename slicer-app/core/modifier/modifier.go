package modifier

import (
	"fmt"

	"metaslicer.local/core/data"
)

// extendedLayer - это разделённый слой, который поддерживает типы
type extendedLayer struct {
	data.PartitionedLayer
	typ        string
	attributes map[string]interface{}
}

// newExtendedLayer возвращает новый PartitionedLayer,
// который поддерживает тип и атрибуты.
// Эти атрибуты могут использоваться для добавления дополнительных частей
// или любых других дополнительных данных.
func newExtendedLayer(layer data.PartitionedLayer, typ ...string) extendedLayer {
	attributes := layer.Attributes()
	if attributes == nil {
		attributes = map[string]interface{}{}
	}

	newType := ""
	if len(typ) > 0 {
		newType = typ[0]
	}

	return extendedLayer{
		PartitionedLayer: layer,
		attributes:       attributes,
		typ:              newType,
	}
}

func (l extendedLayer) Attributes() map[string]interface{} {
	return l.attributes
}

// PartsAttribute извлекает заданный атрибут из слоя.
// Поддерживает только []data.LayerPart как тип.
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращается заполнение.
func PartsAttribute(layer data.PartitionedLayer, typ string) ([]data.LayerPart, error) {
	if attr, ok := layer.Attributes()[typ]; ok {
		parts, ok := attr.([]data.LayerPart)
		if !ok {
			return nil, fmt.Errorf("атрибут %s имеет неправильный тип данных", typ)
		}

		return parts, nil
	}

	return nil, nil
}
