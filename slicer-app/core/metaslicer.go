package metaslicer

import (
	"time"

	"metaslicer.local/core/clip"
	"metaslicer.local/core/data"
	"metaslicer.local/core/gcode"
	"metaslicer.local/core/gcode/renderer"
	"metaslicer.local/core/handler"
	"metaslicer.local/core/modifier"
	"metaslicer.local/core/optimizer"
	"metaslicer.local/core/reader"
	"metaslicer.local/core/slicer"
	"metaslicer.local/core/writer"
)

// MetaSlicer объединяет всю логику для нарезки модели и генерации G-Code файла.
type MetaSlicer struct {
	Options   data.MetaSlicerOptions
	Reader    handler.ModelReader
	Optimizer handler.ModelOptimizer
	Slicer    handler.ModelSlicer
	Modifiers []handler.LayerModifier
	Generator handler.GCodeGenerator
	Writer    handler.GCodeWriter
}

// NewMetaSlicer создает MetaSlicer со всеми встроенными реализациями.
func NewMetaSlicer(options data.Options) *MetaSlicer {
	s := &MetaSlicer{
		Options: options.MetaSlicer,
	}

	// Создание обработчиков
	topBottomPatternFactory := func(min data.MicroPoint, max data.MicroPoint) clip.Pattern {
		return clip.NewLinearPattern(options.Printer.ExtrusionWidth, options.Printer.ExtrusionWidth, min, max, options.Print.InfillRotationDegree, true, false)
	}

	s.Reader = reader.Reader(&options)
	s.Optimizer = optimizer.NewOptimizer(&options)
	s.Slicer = slicer.NewSlicer(&options)
	s.Modifiers = []handler.LayerModifier{
		modifier.NewPerimeterModifier(&options),
		modifier.NewInfillModifier(&options),
		modifier.NewInternalInfillModifier(&options),
		modifier.NewBrimModifier(&options),
		modifier.NewSupportDetectorModifier(&options),
		modifier.NewSupportGeneratorModifier(&options),
	}

	patternSpacing := options.Print.Support.PatternSpacing.ToMicrometer()

	s.Generator = gcode.NewGenerator(
		&options,
		gcode.WithRenderer(renderer.PreLayer{}),
		gcode.WithRenderer(renderer.Skirt{}),
		gcode.WithRenderer(renderer.Brim{}),
		gcode.WithRenderer(renderer.Perimeter{}),

		// Добавление заполнения для генерации поддержек
		gcode.WithRenderer(&renderer.Infill{
			PatternSetup: func(min data.MicroPoint, max data.MicroPoint) clip.Pattern {
				// Увеличиваем bounding box для генерации поддержек (минимум две линии)
				min.SetX(min.X() - patternSpacing)
				min.SetY(min.Y() - patternSpacing)
				max.SetX(max.X() + patternSpacing)
				max.SetY(max.Y() + patternSpacing)
				return clip.NewLinearPattern(options.Printer.ExtrusionWidth, patternSpacing, min, max, 90, false, true)
			},
			AttrName: "support",
			Comments: []string{"TYPE:SUPPORT"},
		}),
		// Интерфейс поддержек генерируется с поворотом на 90° без промежутков между линиями
		gcode.WithRenderer(&renderer.Infill{
			PatternSetup: func(min data.MicroPoint, max data.MicroPoint) clip.Pattern {
				// Увеличиваем bounding box для генерации поддержек (минимум две линии)
				min.SetX(min.X() - patternSpacing)
				min.SetY(min.Y() - patternSpacing)
				max.SetX(max.X() + patternSpacing)
				max.SetY(max.Y() + patternSpacing)
				return clip.NewLinearPattern(options.Printer.ExtrusionWidth, options.Printer.ExtrusionWidth, min, max, 0, false, true)
			},
			AttrName: "supportInterface",
			Comments: []string{"TYPE:SUPPORT"},
		}),

		gcode.WithRenderer(&renderer.Infill{
			PatternSetup: topBottomPatternFactory,
			AttrName:     "bottom",
			Comments:     []string{"TYPE:FILL", "BOTTOM-FILL"},
		}),
		gcode.WithRenderer(&renderer.Infill{
			PatternSetup: topBottomPatternFactory,
			AttrName:     "top",
			Comments:     []string{"TYPE:FILL", "TOP-FILL"},
		}),
		gcode.WithRenderer(&renderer.Infill{
			PatternSetup: func(min data.MicroPoint, max data.MicroPoint) clip.Pattern {
				// TODO: расчет процентов достаточно базовый и может быть неточным

				if options.Print.InfillPercent != 0 {
					mm10 := data.Millimeter(10).ToMicrometer()
					linesPer10mmFor100Percent := mm10 / options.Printer.ExtrusionWidth
					linesPer10mmForInfillPercent := float64(linesPer10mmFor100Percent) * float64(options.Print.InfillPercent) / 100.0

					lineWidth := data.Micrometer(float64(mm10) / linesPer10mmForInfillPercent)

					return clip.NewLinearPattern(options.Printer.ExtrusionWidth, lineWidth, min, max, options.Print.InfillRotationDegree, true, options.Print.InfillZigZag)
				}

				return nil
			},
			AttrName: "infill",
			Comments: []string{"TYPE:FILL", "INTERNAL-FILL"},
		}),
		gcode.WithRenderer(renderer.PostLayer{}),
	)
	s.Writer = writer.Writer()

	return s
}

func (s *MetaSlicer) Process() error {
	startTime := time.Now()

	// 1. Загрузка модели
	s.Options.Logger.Printf("Загрузка модели %v\n", s.Options.InputFilePath)
	models, err := s.Reader.Read(s.Options.InputFilePath)
	if err != nil {
		return err
	}
	s.Options.Logger.Printf("Модель загружена.\nКоличество граней: %v\nРазмеры: min: %v max %v\n", models.FaceCount(), models.Min(), models.Max())

	// 2. Оптимизация модели
	var optimizedModel data.OptimizedModel
	optimizedModel, err = s.Optimizer.Optimize(models)
	if err != nil {
		return err
	}
	s.Options.Logger.Printf("Модель оптимизирована\n")

	//err = optimizedModel.SaveDebugSTL("test.stl")
	//if err != nil {
	//	return err
	//}

	// 3. Нарезка модели на слои
	layers, err := s.Slicer.Slice(optimizedModel)
	if err != nil {
		return err
	}
	s.Options.Logger.Printf("Модель нарезана на %v слоёв\n", len(layers))

	// 4. Модификация слоев
	// Генерация путей периметров, генерация областей заполнения и т.д.
	for _, m := range s.Modifiers {
		m.Init(optimizedModel)
		err = m.Modify(layers)
		if err != nil {
			return err
		}
		s.Options.Logger.Printf("Модификатор %s применён\n", m.GetName())
	}
	s.Options.Logger.Printf("Слои модифицированы: %v\n", len(layers))

	// 5. Генерация G-code из слоев
	s.Generator.Init(optimizedModel)
	finalGcode, err := s.Generator.Generate(layers)
	if err != nil {
		return err
	}

	outputPath := s.Options.OutputFilePath
	if outputPath == "" {
		outputPath = s.Options.InputFilePath + ".gcode"
	}

	err = s.Writer.Write(finalGcode, outputPath)
	s.Options.Logger.Println("Полное время обработки:", time.Now().Sub(startTime))

	return err
}
