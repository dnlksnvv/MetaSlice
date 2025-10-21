// Package gcode реализует генератор G-Code файлов.
package gcode

import (
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

// Renderer используется для добавления G-Code команд на основе текущего слоя и его данных.
// Генератору может быть предоставлено несколько рендереров.
type Renderer interface {
	// Init вызывается один раз в начале и может использоваться для настройки рендерера.
	// Например, паттерны заполнения могут быть созданы в этом методе.
	Init(model data.OptimizedModel)

	// Render вызывается для каждого слоя и предоставленный Builder может использоваться для добавления G-code.
	Render(b *Builder, layerNr int, maxLayer int, layer data.PartitionedLayer, z data.Micrometer, options *data.Options) error
}

type generator struct {
	options *data.Options
	gcode   string
	builder *Builder

	renderers []Renderer
}

func (g *generator) Init(model data.OptimizedModel) {
	for _, renderer := range g.renderers {
		renderer.Init(model)
	}
}

type option func(s *generator)

// WithRenderer добавляет рендерер к генератору.
func WithRenderer(r Renderer) option {
	return func(s *generator) {
		s.renderers = append(s.renderers, r)
	}
}

// NewGenerator возвращает новый генератор Builder, который может быть настроен путем добавления нескольких рендереров с помощью WithRenderer().
func NewGenerator(options *data.Options, generatorOptions ...option) handler.GCodeGenerator {
	g := &generator{
		options: options,
	}

	for _, option := range generatorOptions {
		option(g)
	}

	return g
}

func (g *generator) init() {
	g.builder = NewGCodeBuilder(g.options)
}

// Generate генерирует G-Code, используя рендереры, добавленные к генератору.
// Финальный G-Code просто возвращается как строка.
func (g *generator) Generate(layers []data.PartitionedLayer) (string, error) {
	g.init()

	maxLayer := len(layers) - 1

	for layerNr := range layers {
		g.options.MetaSlicer.Logger.Printf("Рендеринг слоя %d/%d\n", layerNr, maxLayer)
		for _, renderer := range g.renderers {
			z := g.options.Print.InitialLayerThickness + data.Micrometer(layerNr)*g.options.Print.LayerThickness
			err := renderer.Render(g.builder, layerNr, maxLayer, layers[layerNr], z, g.options)
			if err != nil {
				return "", err
			}
		}
	}

	return g.builder.String(), nil
}
