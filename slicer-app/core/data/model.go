// Этот файл предоставляет типы для представления целой 3D модели на различных этапах нарезки.

package data

// Face представляет треугольную грань, которая определяется тремя векторами.
type Face interface {
	Points() [3]MicroVec3
}

// Model представляет полную модель.
type Model interface {
	FaceCount() int
	Face(index int) Face
	Min() MicroVec3
	Max() MicroVec3
}

// OptimizedFace представляет полную, но оптимизированную грань.
// Дополнительно предоставляет индексы соприкасающихся граней.
// Соответствующие другие грани можно найти в соответствующем экземпляре OptimizedModel.
// Поэтому вам всегда нужен экземпляр OptimizedModel.
type OptimizedFace interface {
	Face
	TouchingFaceIndices() [3]int
	MinZ() Micrometer
	MaxZ() Micrometer
}

// OptimizedModel представляет полную, но оптимизированную модель.
// Каждая грань содержит индексы соприкасающихся граней.
type OptimizedModel interface {
	Model

	// Size возвращает размер модели.
	Size() MicroVec3

	OptimizedFace(index int) OptimizedFace
	SaveDebugSTL(filename string) error
}
