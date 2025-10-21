// Пакет handler предоставляет интерфейсы для всех шагов, необходимых для всего процесса генерации GCode из файла модели.

package handler

import "metaslicer.local/core/data"

type Namer interface {
	GetName() string
}

type Named struct {
	Name string
}

func (n Named) GetName() string {
	return n.Name
}

// ModelReader читает модель из файла.
type ModelReader interface {
	Read(filename string) (data.Model, error)
}

// ModelOptimizer может оптимизировать модель и генерирует оптимизированную модель из неё.
type ModelOptimizer interface {
	Optimize(m data.Model) (data.OptimizedModel, error)
}

// ModelSlicer может нарезать оптимизированную модель на несколько слоёв.
type ModelSlicer interface {
	Slice(m data.OptimizedModel) ([]data.PartitionedLayer, error)
}

// LayerModifier может добавлять новые атрибуты к слоям или даже изменять слой напрямую.
type LayerModifier interface {
	Namer
	Init(m data.OptimizedModel)
	Modify(layers []data.PartitionedLayer) error
}

// GCodeGenerator генерирует GCode из заданных слоёв.
// Слои уже модифицированы модификаторами слоёв.
// Поэтому атрибуты, добавленные ими, могут быть использованы.
type GCodeGenerator interface {
	Init(m data.OptimizedModel)
	Generate(layer []data.PartitionedLayer) (string, error)
}

// GCodeWriter записывает заданный GCode в заданное место назначения.
type GCodeWriter interface {
	Write(gcode string, destination string) error
}
