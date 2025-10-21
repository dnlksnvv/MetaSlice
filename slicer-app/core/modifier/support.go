// Этот файл предоставляет модификаторы, необходимые для генерации поддержки.
// Он содержит один supportDetectorModifier и supportGenerationModifier, который предназначен для запуска после детектора,
// чтобы он мог использовать информацию всех слоёв одновременно.

package modifier

import (
	"errors"
	"fmt"
	"math"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

// FullSupport извлекает атрибут "fullSupport" из слоя.
// Если у него неправильный тип, возвращается ошибка.
// Если он не существует, возвращается (nil, nil).
// Если существует, возвращаются области поддержки.
func FullSupport(layer data.PartitionedLayer) ([]data.LayerPart, error) {
	if attr, ok := layer.Attributes()["fullSupport"]; ok {
		fullSupport, ok := attr.([]data.LayerPart)
		if !ok {
			return nil, errors.New("атрибут fullSupport имеет неправильный тип данных")
		}

		return fullSupport, nil
	}

	return nil, nil
}

type supportDetectorModifier struct {
	handler.Named
	options *data.Options
}

func (m supportDetectorModifier) Init(_ data.OptimizedModel) {}

// NewSupportDetectorModifier рассчитывает области, которые нуждаются в поддержке.
// Сохраняет их как атрибут "support" как []data.LayerPart.
// Предназначен как модификатор предварительной обработки.
// Другой модификатор может использовать эту информацию для генерации фактической поддержки.
//
// Как это в основном работает:
// ### = модель
//
// ############
// ############
// ### ___d____  |
// ### |     /   |
// ### |    /    |
// ### h   /     | h = 1 высота слоя
// ### |  /      |
// ### |θ/       |
// ### |/        |
//
// d = h * tan θ
// https://tams.informatik.uni-hamburg.de/publications/2018/MSc_Daniel_Ahlers.pdf
// 4.1.5  Генерация поддержки
//
// "Чтобы получить фактические области, где позже генерируется поддержка,
//
//	предыдущий слой смещается на рассчитанное d, а затем вычитается из текущего слоя.
//	Все области, которые остаются, имеют угол выше порога и нуждаются в поддержке."
func NewSupportDetectorModifier(options *data.Options) handler.LayerModifier {
	return &supportDetectorModifier{
		Named: handler.Named{
			Name: "SupportDetector",
		},
		options: options,
	}
}

func (m supportDetectorModifier) Modify(layers []data.PartitionedLayer) error {
	for layerNr := range layers {
		if !m.options.Print.Support.Enabled {
			return nil
		}

		// Игнорировать верхний слой, чтобы избежать выхода за границы индекса
		// и также игнорировать самые нижние слои на основе
		// значения TopGapLayers, потому что результат устанавливается в layerNr - TopGapLayers.
		if layerNr == len(layers)-1 || layerNr < m.options.Print.Support.TopGapLayers {
			continue
		}

		// рассчитать расстояние (d):
		distance := float64(m.options.Print.LayerThickness) * math.Tan(data.ToRadians(float64(m.options.Print.Support.ThresholdAngle)))

		// сместить слой на d
		cl := clip.NewClipper()
		offsetLayer := cl.InsetLayer(layers[layerNr].LayerParts(), data.Micrometer(-math.Round(distance)), 1, -data.Micrometer(-math.Round(distance))/2).ToOneDimension()

		// вычесть результат из следующего слоя
		support, ok := cl.Difference(layers[layerNr+1].LayerParts(), offsetLayer)
		if !ok {
			return errors.New("не удалось рассчитать части поддержки")
		}

		// сделать поддержку немного больше, чтобы обеспечить по крайней мере две линии в большинстве мест
		support = cl.InsetLayer(support, -m.options.Print.Support.PatternSpacing.ToMicrometer()*3, 1, m.options.Print.Support.PatternSpacing.ToMicrometer()*3/2).ToOneDimension()

		// Сохранить результат в текущем слое минус TopGapLayers, чтобы пропустить количество TopGapLayers
		newLayer := newExtendedLayer(layers[layerNr-m.options.Print.Support.TopGapLayers])
		if len(support) > 0 {
			newLayer.attributes["support"] = support
		}
		layers[layerNr-m.options.Print.Support.TopGapLayers] = newLayer
	}

	return nil
}

type supportGeneratorModifier struct {
	handler.Named
	options *data.Options
}

func (m supportGeneratorModifier) Init(_ data.OptimizedModel) {}

// NewSupportGeneratorModifier генерирует фактические области для поддержки из областей, которые нуждаются в поддержке.
// Расширяет эти области вниз до первого слоя или до касания модели.
// Также генерирует интерфейсные части (самые верхние слои поддержки, которые заполняются по-разному)
// и удаляет их из обычных областей поддержки.
func NewSupportGeneratorModifier(options *data.Options) handler.LayerModifier {
	return &supportGeneratorModifier{
		Named: handler.Named{
			Name: "SupportGenerator",
		},
		options: options,
	}
}

func (m supportGeneratorModifier) Modify(layers []data.PartitionedLayer) error {
	var lastSupport []data.LayerPart = nil

	// для каждого слоя, начиная со 2-го верхнего слоя (верхний слой не будет нуждаться в поддержке)
	for layerNr := len(layers) - 2; layerNr >= 0; layerNr-- {
		if !m.options.Print.Support.Enabled || layerNr == 0 {
			return nil
		}

		// использовать результат из последнего раунда или, если его не существует, загрузить поддержку текущего слоя
		currentSupport := lastSupport
		if currentSupport == nil {
			var err error
			currentSupport, err = PartsAttribute(layers[layerNr], "support")
			if err != nil {
				return err
			}
		}

		// загрузить поддержку, необходимую для слоя ниже
		belowSupport, err := PartsAttribute(layers[layerNr-1], "support")
		if err != nil {
			return err
		}

		if len(currentSupport) == 0 && len(belowSupport) == 0 {
			continue
		}

		cl := clip.NewClipper()

		// объединить их
		result, ok := cl.Union(currentSupport, belowSupport)
		if !ok {
			return fmt.Errorf("не удалось объединить поддержки для слоя %d для генерации поддержки", layerNr)
		}

		// сделать слой немного больше, чтобы создать зазор между поддержкой и моделью
		biggerLayer := cl.InsetLayer(layers[layerNr-1].LayerParts(), -m.options.Print.Support.Gap.ToMicrometer(), 1, m.options.Print.Support.Gap.ToMicrometer()/2).ToOneDimension()

		// вычесть модель из результата
		actualSupport, ok := cl.Difference(result, biggerLayer)
		if !ok {
			return fmt.Errorf("не удалось вычесть модель из поддержек для слоя %d", layerNr)
		}

		var interfaceParts []data.LayerPart
		var actualWithoutInterfaceParts []data.LayerPart

		if actualSupport != nil {

			// Получить верхние части поддержки для расчёта областей, где должна генерироваться интерфейсная схема поддержки.
			// Учитывается конфигурация для количества интерфейсных слоёв.
			layerNrAboveInterface := layerNr + m.options.Print.Support.InterfaceLayers - 1 // -1, потому что мы всегда рассчитываем поддержку для слоя ниже
			if layerNrAboveInterface >= len(layers) {
				layerNrAboveInterface = len(layers) - 1
			}

			c := clip.NewClipper()

			supportAboveInterface, err := PartsAttribute(layers[layerNrAboveInterface], "fullSupport")
			if err != nil {
				return err
			}

			interfaceParts, ok = c.Difference(actualSupport, supportAboveInterface)
			if !ok {
				return errors.New("ошибка при расчёте интерфейсных частей")
			}

			actualWithoutInterfaceParts, ok = c.Difference(actualSupport, interfaceParts)
			if !ok {
				return errors.New("ошибка при расчёте фактической поддержки без интерфейсных частей")
			}

			// Если в этом слое есть brim, удалить его из поддержки, чтобы избежать перекрытий.
			brimArea, err := BrimOuterDimension(layers[layerNr-1])
			if err != nil {
				return err
			}
			if brimArea != nil {
				interfaceParts, ok = c.Difference(interfaceParts, brimArea)
				actualWithoutInterfaceParts, ok = c.Difference(actualWithoutInterfaceParts, brimArea)
			}
		}

		lastSupport = actualSupport

		// сохранить поддержку как фактическую поддержку для рендеринга слоя ниже
		newLayer := newExtendedLayer(layers[layerNr-1])
		if len(actualSupport) > 0 {
			// этот атрибут не используется для рендеринга, а вместо этого для расчёта интерфейсных частей для следующих слоёв.
			newLayer.attributes["fullSupport"] = actualSupport
		}
		if len(interfaceParts) > 0 {
			newLayer.attributes["supportInterface"] = interfaceParts
		}

		if len(actualWithoutInterfaceParts) > 0 {
			// заменить поддержку из модификатора обнаружения
			newLayer.attributes["support"] = actualWithoutInterfaceParts
		} else {
			// удалить возможно существующую поддержку из модификатора обнаружения
			newLayer.attributes["support"] = []data.LayerPart{}
		}
		layers[layerNr-1] = newLayer
	}
	return nil
}
