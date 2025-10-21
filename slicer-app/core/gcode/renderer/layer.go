// Этот файл предоставляет рендереры для G-code, вставляемого на определенных слоях.

package renderer

import (
	"fmt"
	"strings"

	"metaslicer.local/core/data"
	"metaslicer.local/core/gcode"
)

var (
	HotendTempCodes    = []string{"M104", "M109"}
	BedTempCodes       = []string{"M140", "M190"}
	BedTempTemplate    = "{print_bed_temperature}"
	HotendTempTemplate = "{print_temperature}"
)

// PreLayer добавляет начальный G-code, сбрасывает скорости экструзии на каждом слое и включает вентилятор после определенного слоя.
type PreLayer struct{}

func (PreLayer) Init(model data.OptimizedModel) {}

func (PreLayer) Render(b *gcode.Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error {
	if layerNr == 0 {
		b.AddComment("Generated with MetaSlicer")
		b.AddComment("______________________")

		if options.Printer.ForceSafeStartStopGCode {
			if options.Printer.HasHeatedBed && !options.Printer.StartGCode.DoesInstructionContainCodes(BedTempCodes) {
				b.AddComment("УСТАНОВКА ТЕМПЕРАТУРЫ СТОЛА")
				b.AddCommand("M190 S%d ; нагрев и ожидание стола", options.Filament.InitialBedTemperature)
			}

			if !options.Printer.StartGCode.DoesInstructionContainCodes(HotendTempCodes) {
				b.AddComment("УСТАНОВКА ТЕМПЕРАТУРЫ ХОТЭНДА")
				b.AddCommand("M109 S%d ; ожидание температуры хотэнда", options.Filament.InitialHotEndTemperature)
			}

		}
		b.AddComment("СТАРТОВЫЙ GCODE")
		// Начальный G-code
		for _, instruction := range options.Printer.StartGCode.GCodeLines {
			if strings.Contains(instruction, BedTempTemplate) {
				instruction = strings.Replace(instruction, BedTempTemplate, fmt.Sprint(options.Filament.InitialBedTemperature), -1)
			}
			if strings.Contains(instruction, HotendTempTemplate) {
				instruction = strings.Replace(instruction, HotendTempTemplate, fmt.Sprint(options.Filament.InitialHotEndTemperature), -1)
			}
			b.AddCommand(instruction)
		}

		b.AddCommand("G92 E0 ; сброс расстояния экструзии")

		b.SetExtrusion(options.Print.InitialLayerThickness, options.Printer.ExtrusionWidth)

		// Установка скоростей
		b.SetExtrudeSpeed(options.Print.LayerSpeed)
		b.SetMoveSpeed(options.Print.MoveSpeed)

		// Установка ретракта
		b.SetRetractionSpeed(options.Filament.RetractionSpeed)
		b.SetRetractionAmount(options.Filament.RetractionLength)
		b.SetRetractionZHop(options.Filament.RetractionZHop)

		// Принудительная InitialLayerSpeed для первого слоя
		b.SetExtrudeSpeedOverride(options.Print.IntialLayerSpeed)
	} else if layerNr == 1 {
		b.SetExtrusion(options.Print.LayerThickness, options.Printer.ExtrusionWidth)
	}

	b.AddComment("LAYER:%v", layerNr)

	if layerNr > 0 {
		b.DisableExtrudeSpeedOverride()
		b.SetExtrudeSpeed(options.Print.LayerSpeed)
	}

	if fanSpeed, ok := options.Filament.FanSpeed.LayerToSpeedLUT[layerNr]; ok {
		if fanSpeed == 0 {
			b.AddCommand("M107 ; выключить вентилятор")
		} else {
			b.AddCommand("M106 S%d; изменить скорость вентилятора", fanSpeed)
		}
	}

	if layerNr == options.Filament.InitialTemperatureLayerCount {
		// Установка нормальной температуры
		// это делается без ожидания
		b.AddComment("УСТАНОВКА_ТЕМПЕРАТУРЫ")
		b.AddCommand("M140 S%d", options.Filament.BedTemperature)
		b.AddCommand("M104 S%d", options.Filament.HotEndTemperature)
	}

	return nil
}

// PostLayer добавляет G-Code на последнем слое.
type PostLayer struct{}

func (PostLayer) Init(model data.OptimizedModel) {}

func (PostLayer) Render(b *gcode.Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error {
	// Конечный G-code
	if layerNr == maxLayer {
		b.AddComment("КОНЕЧНЫЙ_GCODE")
		b.SetExtrusion(options.Print.LayerThickness, options.Printer.ExtrusionWidth)

		if options.Printer.ForceSafeStartStopGCode {
			// Отключение нагревателей
			if !options.Printer.EndGCode.DoesInstructionContainCodes(HotendTempCodes) {
				b.AddCommand("M104 S0 ; Установить хотэнд на 0C (выкл)")
			}

			if options.Printer.HasHeatedBed && !options.Printer.EndGCode.DoesInstructionContainCodes(BedTempCodes) {
				b.AddCommand("M140 S0 ; Установить стол на 0C (выкл)")
			}
		}
		for _, instruction := range options.Printer.EndGCode.GCodeLines {
			b.AddCommand(instruction)
		}

	}

	return nil
}
