// Этот файл предоставляет все опции MetaSlicer.

package data

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	flag "github.com/spf13/pflag"
)

// Реализуем интерфейс Value для всех типов, которые могут встречаться в параметрах
func (m Micrometer) String() string {
	return strconv.FormatInt(int64(m), 10)
}

func (m *Micrometer) Set(s string) error {
	v, err := strconv.ParseInt(s, 0, 64)
	*m = Micrometer(v)
	return err
}

func (m Micrometer) Type() string {
	return "Micrometer"
}

func (m Millimeter) String() string {
	return strconv.FormatFloat(float64(m), 'f', 3, 32)
}

func (m *Millimeter) Set(s string) error {
	v, err := strconv.ParseFloat(s, 32)
	*m = Millimeter(v)
	return err
}

func (m Millimeter) Type() string {
	return "Millimeter"
}

func (v microVec3) String() string {
	return v.X().String() + "_" + v.Y().String() + "_" + v.Z().String()
}

func (v *microVec3) Set(s string) error {
	const errorMsg = "строка должна содержать три целых числа, разделенных _"
	parts := strings.Split(s, "_")
	if len(parts) != 3 {
		return errors.New(errorMsg)
	}

	result := microVec3{}

	if err := result.x.Set(parts[0]); err != nil {
		return errors.New(errorMsg)
	}

	if err := result.y.Set(parts[1]); err != nil {
		return errors.New(errorMsg)
	}

	if err := result.z.Set(parts[2]); err != nil {
		return errors.New(errorMsg)
	}

	v.x = result.x
	v.y = result.y
	v.z = result.z

	return nil
}

func (v microVec3) Type() string {
	return "Micrometer"
}

// NewDefaultFanSpeedOptions создает экземпляр FanSpeedOptions
// и устанавливает полную скорость вентилятора (255) на слое 3.
func NewDefaultFanSpeedOptions() FanSpeedOptions {
	fo := FanSpeedOptions{}
	fo.LayerToSpeedLUT = make(map[int]int)
	fo.LayerToSpeedLUT[2] = 255
	return fo
}

func (f FanSpeedOptions) Type() string {
	return "FanSpeedOptions"
}

func (f FanSpeedOptions) String() string {
	var s []string
	for k, v := range f.LayerToSpeedLUT {
		s = append(s, fmt.Sprintf("%d=%d", k, v))
	}
	return strings.Join(s, ",")
}

// Set принимает строку в формате layerNo2=FanSpeed2,LayerNo2=FanSpeed2
// Проверяет, что скорость вентилятора находится в допустимом диапазоне 0-255.
// Также подтверждает, что слой не меньше 0.
func (f *FanSpeedOptions) Set(s string) error {
	errMessage := "управление вентилятором должно быть в формате layernum=fanspeed<0-255>,layernum=fanspeed<0-255>"
	sp := strings.Split(s, ",")
	lut := make(map[int]int, len(sp))
	for _, kvp := range sp {
		kv := strings.Split(kvp, "=")
		if len(kv) == 2 {
			layer, layerErr := strconv.Atoi(kv[0])
			speed, speedErr := strconv.Atoi(kv[1])
			if layerErr != nil || speedErr != nil || layer < 0 || speed < 0 || speed > 255 {
				return errors.New(errMessage)
			}
			lut[layer] = speed
		} else {
			return errors.New(errMessage)
		}
	}

	f.LayerToSpeedLUT = lut
	return nil
}

// GCodeHunk хранит блок G-code в виде массива строк.
type GCodeHunk struct {
	GCodeLines []string
}

// NewGCodeHunk создает новый GCodeHunk с предоставленным массивом строк.
func NewGCodeHunk(rows []string) GCodeHunk {
	return GCodeHunk{GCodeLines: rows}
}

// GetInstructionCode парсит предоставленные строки для извлечения первой части строки
// и создает массив из тех, которые являются M или G кодами.
func (gch GCodeHunk) GetInstructionCode() []string {
	var codes []string
	for _, instruction := range gch.GCodeLines {
		code := strings.Split(strings.TrimSpace(instruction), " ")[0]
		if code[0] == 'G' || code[0] == 'M' {
			codes = append(codes, code)
		}
	}
	return codes
}

// DoesInstructionContainCodes проверяет коды, извлеченные из предоставленных строк G-code, и определяет, содержатся ли ожидаемые коды.
// Проверка выполняется для любого, а не всех, и завершается быстро, т.е. при первом совпадении вернет true.
func (gch GCodeHunk) DoesInstructionContainCodes(targetCodes []string) bool {
	contained := false
	for _, instruction := range gch.GCodeLines {
		code := strings.Split(strings.TrimSpace(instruction), " ")[0]
		for _, targetCode := range targetCodes {
			if strings.Contains(code, targetCode) {
				contained = true
				break
			}
		}
		if contained {
			break
		}
	}
	return contained
}

// Type используется pflag для построения текста помощи
func (gch GCodeHunk) Type() string {
	return "gcode"
}

// String используется pflag для показа примера на основе настроек по умолчанию
func (gch GCodeHunk) String() string {
	return strings.Join(gch.GCodeLines, "\n")
}

// Set используется pflag для установки значения на основе ввода командной строки
func (gch *GCodeHunk) Set(s string) error {
	const errorMsg = "инструкции должны быть разделены \\n"
	if !strings.Contains(s, "\n") {
		return errors.New(errorMsg)
	}
	parts := strings.Split(s, "\n")
	var result []string
	for _, row := range parts {
		trimmedRow := strings.TrimSpace(row)
		if len(trimmedRow) > 0 {
			result = append(result, row)
		}
	}
	gch.GCodeLines = result
	return nil
}

// PrintOptions содержит все специфичные для печати опции MetaSlicer.
type PrintOptions struct {
	// IntialLayerSpeed - скорость только для первого слоя в мм в секунду.
	IntialLayerSpeed Millimeter

	// LayerSpeed - скорость для всех слоев, кроме первого, в мм в секунду.
	LayerSpeed Millimeter

	// OuterPerimeterSpeed - скорость только для внешних периметров в мм в секунду.
	OuterPerimeterSpeed Millimeter

	// MoveSpeed - скорость для всех перемещений без печати в мм в секунду.
	MoveSpeed Millimeter

	// InitialLayerThickness - толщина слоя для первого слоя.
	InitialLayerThickness Micrometer

	// LayerThickness - толщина для всех слоев, кроме первого.
	LayerThickness Micrometer

	// InsetCount - количество периметров.
	InsetCount int

	// InfillOverlapPercent - процент перекрытия в периметры.
	InfillOverlapPercent int

	// AdditionalInternalInfillOverlapPercent - процент, используемый для увеличения внутреннего
	// заполнения (заполнения, не заблокированного периметрами), чтобы оно немного росло в модель.
	AdditionalInternalInfillOverlapPercent int

	// InfillPercent - количество заполнения, которое должно быть сгенерировано.
	InfillPercent int

	// InfillRotationDegree - поворот, используемый для заполнения.
	InfillRotationDegree int

	// InfillZigZag устанавливает, должно ли заполнение использовать соединенные линии в форме зигзага.
	InfillZigZag bool

	// NumberBottomLayers - количество слоев, на которые нижние слои должны расти в модель.
	NumberBottomLayers int

	// NumberTopLayers - количество слоев, на которые верхние слои должны расти в модель.
	NumberTopLayers int

	Support SupportOptions

	BrimSkirt BrimSkirtOptions
}

// FilamentOptions содержит все специфичные для филамента опции MetaSlicer.
type FilamentOptions struct {
	// FilamentDiameter - диаметр филамента, используемый принтером, в микрометрах.
	FilamentDiameter Micrometer

	// InitialBedTemperature - температура подогреваемого стола для первых слоев.
	InitialBedTemperature int

	// InitialHotEndTemperature - температура хотэнда для первых слоев.
	InitialHotEndTemperature int

	// BedTemperature - температура подогреваемого стола после первых слоев.
	BedTemperature int

	// HotEndTemperature - температура хотэнда после первых слоев.
	HotEndTemperature int

	// InitialTemperatureLayerCount - количество слоев, которые используют начальные температуры.
	// После этого количества слоев используются нормальные температуры.
	InitialTemperatureLayerCount int

	// RetractionSpeed - скорость, используемая для ретракта, в мм/с.
	RetractionSpeed Millimeter

	// RetractionLength - величина ретракта в миллиметрах.
	RetractionLength Millimeter

	// RetractionZHop - величина подъема головки при ретракте в миллиметрах.
	RetractionZHop Millimeter

	// FanSpeed - скорость основного вентилятора (вентилятор 0) на заданных слоях
	FanSpeed FanSpeedOptions

	// ExtrusionMultiplier - множитель в %, используемый для изменения количества экструдируемого филамента.
	ExtrusionMultiplier int
}

// SupportOptions содержит все специфичные для поддержек опции MetaSlicer.
type SupportOptions struct {
	// Enabled включает генерацию структур поддержки.
	Enabled bool

	// ThresholdAngle - угол, до которого поддержка не генерируется.
	ThresholdAngle int

	// TopGapLayers - количество слоев без поддержки.
	TopGapLayers int

	// InterfaceLayers - количество слоев, которые заполняются по-другому как интерфейс к объекту.
	InterfaceLayers int

	// PatternSpacing - расстояние, используемое для создания паттерна поддержки.
	PatternSpacing Millimeter

	// Gap - зазор между моделью и поддержкой.
	Gap Millimeter
}

// BrimSkirtOptions содержит все опции для генерации брима и юбки.
type BrimSkirtOptions struct {
	// SkirtCount - количество линий юбки вокруг начального слоя.
	SkirtCount int

	// SkirtDistance - расстояние между моделью (или самыми внешними линиями брима) и самой внутренней линией юбки.
	SkirtDistance Millimeter

	// BrimCount указывает количество линий брима вокруг частей начального слоя.
	BrimCount int
}

// FanSpeedOptions используется для управления скоростью вентилятора на заданных слоях.
type FanSpeedOptions struct {
	LayerToSpeedLUT map[int]int
}

// PrinterOptions содержит все специфичные для принтера опции MetaSlicer.
type PrinterOptions struct {
	// ExtrusionWidth - диаметр вашего сопла.
	ExtrusionWidth Micrometer

	// Center - точка, где модель окончательно размещается.
	Center MicroVec3

	// ForceSafeStartStopGCode переключает принудительную установку температур в начале/конце печати.
	ForceSafeStartStopGCode bool

	// HasHeatedBed переключает, добавлять ли настройки температуры стола в G-code.
	HasHeatedBed bool

	// StartGCode содержит массив строк для добавления в начало сгенерированного G-code.
	StartGCode GCodeHunk

	// EndGCode содержит массив строк для добавления в конец сгенерированного G-code.
	EndGCode GCodeHunk
}

// MetaSlicerOptions содержит все опции, связанные с самим MetaSlicer.
type MetaSlicerOptions struct {
	// PrintVersion указывает, должна ли выводиться версия MetaSlicer.
	PrintVersion bool

	// InputFilePath указывает путь к входному STL файлу.
	InputFilePath string

	// OutputFilePath указывает путь к выходному G-code файлу.
	OutputFilePath string

	// Logger может использоваться для перенаправления вывода лога куда угодно.
	// Весь вывод в MetaSlicer просто вызывает этот логгер.
	Logger *log.Logger
}

// SlicingOptions содержит все опции, связанные с нарезкой модели.
type SlicingOptions struct {
	// MeldDistance - расстояние, в пределах которого две точки
	// считаются одной точкой.
	MeldDistance Micrometer

	// JoinPolygonSnapDistance - расстояние, используемое для проверки, можно ли
	// объединить два открытых полигона в один больший полигон.
	// Проверяется по начальным и конечным точкам полигонов.
	JoinPolygonSnapDistance Micrometer

	// FinishPolygonSnapDistance - максимальное расстояние между начальной и конечной точками
	// полигона, используемое для проверки, можно ли закрыть открытый полигон.
	FinishPolygonSnapDistance Micrometer
}

// Options содержит все опции MetaSlicer.
type Options struct {
	Slicing    SlicingOptions
	Printer    PrinterOptions
	Filament   FilamentOptions
	Print      PrintOptions
	MetaSlicer MetaSlicerOptions
}

func (o Options) SetHasHeatedBed(val bool) Options {
	o.Printer.HasHeatedBed = val
	return o
}

func DefaultOptions() Options {
	return Options{
		Slicing: SlicingOptions{
			MeldDistance:              30,
			JoinPolygonSnapDistance:   160,
			FinishPolygonSnapDistance: 1000,
		},
		Print: PrintOptions{
			IntialLayerSpeed:                       30,
			LayerSpeed:                             60,
			OuterPerimeterSpeed:                    40,
			MoveSpeed:                              150,
			InitialLayerThickness:                  200,
			LayerThickness:                         200,
			InsetCount:                             2,
			InfillOverlapPercent:                   50,
			AdditionalInternalInfillOverlapPercent: 400,
			InfillPercent:                          20,
			InfillRotationDegree:                   45,
			InfillZigZag:                           false,
			NumberBottomLayers:                     3,
			NumberTopLayers:                        4,
			Support: SupportOptions{
				Enabled:         false,
				ThresholdAngle:  60,
				TopGapLayers:    3,
				InterfaceLayers: 2,
				PatternSpacing:  Millimeter(2.5),
				Gap:             Millimeter(0.6),
			},
			BrimSkirt: BrimSkirtOptions{
				SkirtCount:    2,
				SkirtDistance: Millimeter(5),
				BrimCount:     0,
			},
		},
		Filament: FilamentOptions{
			FilamentDiameter:             Millimeter(1.75).ToMicrometer(),
			InitialBedTemperature:        60,
			InitialHotEndTemperature:     205,
			BedTemperature:               55,
			HotEndTemperature:            200,
			InitialTemperatureLayerCount: 3,
			RetractionSpeed:              30,
			RetractionLength:             Millimeter(2),
			RetractionZHop:               0,
			FanSpeed:                     NewDefaultFanSpeedOptions(),
			ExtrusionMultiplier:          100,
		},
		Printer: PrinterOptions{
			ExtrusionWidth: 400,
			Center: NewMicroVec3(
				Millimeter(100).ToMicrometer(),
				Millimeter(100).ToMicrometer(),
				0,
			),
			ForceSafeStartStopGCode: true,
			HasHeatedBed:            true,
			StartGCode: NewGCodeHunk(
				[]string{
					";SET BED TEMP",
					"M190 S{print_bed_temperature} ; heat and wait for bed",
					";SET HOTEND TEMP",
					"M109 S{print_temperature} ; wait for hot end temperature",
					"M107 ; disable fan",
					"G1 Z5 F5000 ; lift nozzle",
				}),
			EndGCode: NewGCodeHunk(
				[]string{
					"M107 ; disable fan",
					"G28 X0  ; home X axis to get head out of the way",
					"M84 ;steppers off",
				}),
		},
		MetaSlicer: MetaSlicerOptions{
			PrintVersion:   false,
			InputFilePath:  "",
			OutputFilePath: "",
			Logger:         log.New(os.Stdout, "", 0),
		},
	}
}

// ParseFlags парсит флаги командной строки.
// Возвращает опции по умолчанию, но устанавливает все переданные опции.
func ParseFlags() Options {
	options := DefaultOptions()

	flag.Usage = func() {
		_, _ = fmt.Fprintf(os.Stderr, "Usage of metaslicer: metaslicer STL_FILE [flags]\n")
		flag.PrintDefaults()
	}

	// Опции MetaSlicer
	flag.BoolVarP(&options.MetaSlicer.PrintVersion, "version", "v", false, "Вывести версию MetaSlicer.")
	flag.StringVarP(&options.MetaSlicer.OutputFilePath, "output", "o", options.MetaSlicer.OutputFilePath, "Путь к выходному G-code файлу. По умолчанию это путь входного файла с расширением .gcode.")

	// Опции нарезки
	flag.Var(&options.Slicing.MeldDistance, "meld-distance", "Расстояние, в пределах которого две точки считаются одной точкой.")
	flag.Var(&options.Slicing.JoinPolygonSnapDistance, "join-polygon-snap-distance", "Расстояние для проверки, можно ли объединить два открытых полигона в один больший. Проверяется по начальным и конечным точкам полигонов.")
	flag.Var(&options.Slicing.FinishPolygonSnapDistance, "finish-polygon-snap-distance", "Максимальное расстояние между начальной и конечной точками полигона для проверки, можно ли закрыть открытый полигон.")

	// Опции печати
	flag.Var(&options.Print.IntialLayerSpeed, "initial-layer-speed", "Скорость только для первого слоя в мм в секунду.")
	flag.Var(&options.Print.LayerSpeed, "layer-speed", "Скорость для всех слоев, кроме первого, в мм в секунду.")
	flag.Var(&options.Print.OuterPerimeterSpeed, "outer-perimeter-speed", "Скорость только для внешних периметров.")
	flag.Var(&options.Print.MoveSpeed, "move-speed", "Скорость для всех перемещений без печати.")
	flag.Var(&options.Print.InitialLayerThickness, "initial-layer-thickness", "Толщина слоя для первого слоя.")
	flag.Var(&options.Print.LayerThickness, "layer-thickness", "Толщина для всех слоев, кроме первого.")
	flag.IntVar(&options.Print.InsetCount, "inset-count", options.Print.InsetCount, "Количество периметров.")
	flag.IntVar(&options.Print.InfillOverlapPercent, "infill-overlap-percent", options.Print.InfillOverlapPercent, "Процент перекрытия в периметры.")
	flag.IntVar(&options.Print.AdditionalInternalInfillOverlapPercent, "additional-internal-infill-overlap-percent", options.Print.AdditionalInternalInfillOverlapPercent, "Процент для увеличения внутреннего заполнения (не заблокированного периметрами), чтобы оно росло в модель.")
	flag.IntVar(&options.Print.InfillPercent, "infill-percent", options.Print.InfillPercent, "Количество заполнения, которое должно быть сгенерировано.")
	flag.IntVar(&options.Print.InfillRotationDegree, "infill-rotation-degree", options.Print.InfillRotationDegree, "Поворот, используемый для заполнения.")
	flag.BoolVar(&options.Print.InfillZigZag, "infill-zig-zag", options.Print.InfillZigZag, "Устанавливает, должно ли заполнение использовать соединенные линии в форме зигзага.")
	flag.IntVar(&options.Print.NumberBottomLayers, "number-bottom-layers", options.Print.NumberBottomLayers, "Количество нижних слоев.")
	flag.IntVar(&options.Print.NumberTopLayers, "number-top-layers", options.Print.NumberTopLayers, "Количество верхних слоев.")

	// Опции поддержек
	flag.BoolVar(&options.Print.Support.Enabled, "support-enabled", options.Print.Support.Enabled, "Включает генерацию структур поддержки.")
	flag.IntVar(&options.Print.Support.ThresholdAngle, "support-threshold-angle", options.Print.Support.ThresholdAngle, "Угол, до которого поддержка не генерируется.")
	flag.IntVar(&options.Print.Support.TopGapLayers, "support-top-gap-layers", options.Print.Support.TopGapLayers, "Количество слоев без поддержки.")
	flag.IntVar(&options.Print.Support.InterfaceLayers, "support-interface-layers", options.Print.Support.InterfaceLayers, "Количество слоев интерфейса к объекту.")
	flag.Var(&options.Print.Support.PatternSpacing, "support-pattern-spacing", "Расстояние для создания паттерна поддержки.")
	flag.Var(&options.Print.Support.Gap, "support-gap", "Зазор между моделью и поддержкой.")

	// Опции брима и юбки
	flag.IntVar(&options.Print.BrimSkirt.SkirtCount, "skirt-count", options.Print.BrimSkirt.SkirtCount, "Количество линий юбки вокруг начального слоя.")
	flag.Var(&options.Print.BrimSkirt.SkirtDistance, "skirt-distance", "Расстояние между моделью (или внешними линиями брима) и внутренней линией юбки.")
	flag.IntVar(&options.Print.BrimSkirt.BrimCount, "brim-count", options.Print.BrimSkirt.BrimCount, "Количество линий брима вокруг частей начального слоя.")

	// Опции филамента
	flag.Var(&options.Filament.FilamentDiameter, "filament-diameter", "Диаметр филамента, используемый принтером.")
	flag.IntVar(&options.Filament.InitialBedTemperature, "initial-bed-temperature", options.Filament.InitialBedTemperature, "Температура подогреваемого стола для первых слоев.")
	flag.IntVar(&options.Filament.InitialHotEndTemperature, "initial-hot-end-temperature", options.Filament.InitialHotEndTemperature, "Температура хотэнда для первых слоев.")
	flag.IntVar(&options.Filament.BedTemperature, "bed-temperature", options.Filament.BedTemperature, "Температура подогреваемого стола после первых слоев.")
	flag.IntVar(&options.Filament.HotEndTemperature, "hot-end-temperature", options.Filament.HotEndTemperature, "Температура хотэнда после первых слоев.")
	flag.IntVar(&options.Filament.InitialTemperatureLayerCount, "initial-temperature-layer-count", options.Filament.InitialTemperatureLayerCount, "Количество слоев, использующих начальные температуры. После этого используются нормальные температуры.")
	flag.Var(&options.Filament.RetractionSpeed, "retraction-speed", "Скорость ретракта в мм/с.")
	flag.Var(&options.Filament.RetractionLength, "retraction-length", "Величина ретракта в миллиметрах.")
	flag.Var(&options.Filament.RetractionZHop, "retraction-z-hop", "Величина подъема головки при ретракте в миллиметрах.")
	flag.Var(&options.Filament.FanSpeed, "fan-speed", "Слой/скорость вентилятора через запятую. Например: --fan-speed 3=20,10=40 означает на слое 3 установить вентилятор на 20, на слое 10 - на 40. Скорость от 0-255.")
	flag.IntVar(&options.Filament.ExtrusionMultiplier, "extrusion-multiplier", options.Filament.ExtrusionMultiplier, "Множитель в % для изменения количества экструдируемого филамента. Может использоваться для компенсации недо/переэкструзии.")

	// Опции принтера
	flag.Var(&options.Printer.ExtrusionWidth, "extrusion-width", "Диаметр вашего сопла.")
	center := microVec3{
		options.Printer.Center.X(),
		options.Printer.Center.Y(),
		options.Printer.Center.Z(),
	}
	flag.Var(&center, "center", "Точка, где модель окончательно размещается.")
	flag.BoolVar(&options.Printer.ForceSafeStartStopGCode, "force-safe-gcode", options.Printer.ForceSafeStartStopGCode, "Принудительно устанавливать температуры в начальном и конечном G-code.")
	flag.BoolVar(&options.Printer.HasHeatedBed, "has-heated-bed", options.Printer.HasHeatedBed, "Должен ли стол нагреваться?")
	flag.Var(&options.Printer.StartGCode, "start-gcode", "Инструкции для начального блока G-code.")
	flag.Var(&options.Printer.EndGCode, "end-gcode", "Инструкции для конечного блока G-code.")

	flag.Parse()

	options.Printer.Center = &center

	// Использовать первый аргумент как путь.
	if flag.NArg() > 0 {
		options.MetaSlicer.InputFilePath = flag.Args()[0]
	}

	return options
}
