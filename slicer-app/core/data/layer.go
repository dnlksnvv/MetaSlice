// Этот файл предоставляет некоторые типы, необходимые для представления слоёв на различных этапах нарезки.

package data

import go_convex_hull_2d "github.com/furstenheim/go-convex-hull-2d"

// Path - это простой список точек.
// Может использоваться для представления полигонов (если они замкнуты) или просто линий.
type Path []MicroPoint

// IsAlmostFinished возвращает true, если путь представляет почти замкнутый полигон.
// Проверяет, меньше ли расстояние между первой и последней точкой
// чем заданное пороговое расстояние.
func (p Path) IsAlmostFinished(distance Micrometer) bool {
	return p[0].Sub(p[len(p)-1]).ShorterThanOrEqual(distance)
}

// Simplify удаляет последовательные сегменты линий с одинаковой ориентацией и изменяет этот полигон.
// Если параметр равен -1, используется значение по умолчанию.
//
// Удаляет вершины, которые соединены с сегментами линий, которые оба слишком малы.
// Удаляет вершины, которые отклоняются от прямой линии от предыдущей и следующей вершины на слишком малую величину.
//
// Критерии:
// 1. Никогда не удалять вершину, если любой из связанных сегментов больше, чем \p smallest_line_segment
// 2. Никогда не удалять вершину, если расстояние между этой вершиной и итоговым полигоном будет выше, чем \p allowed_error_distance
// 3. Simplify использует эвристику и не обязательно удаляет все удаляемые вершины по критериям выше.
// 4. Но simplify никогда не может нарушать эти критерии.
// 5. За исключением случаев, когда сегменты или расстояние меньше ошибки округления в 5 микрон
//
// smallestLineSegmentSquared - максимальная квадратичная длина удалённых сегментов линий
// allowedErrorDistanceSquared - квадрат расстояния средней точки до сегмента линии последовательной и предыдущей точки, для которой средняя точка удаляется
//
// Примечание: это напрямую портировано из более новой версии CuraEngine.
func (p Path) Simplify(smallestLineSegmentSquared, allowedErrorDistanceSquared Micrometer) Path {
	if smallestLineSegmentSquared == -1 {
		smallestLineSegmentSquared = 100
	}

	if allowedErrorDistanceSquared == -1 {
		allowedErrorDistanceSquared = 25
	}

	if len(p) <= 2 {
		return Path{}
	}
	if len(p) == 3 {
		return p
	}

	newPath := Path{}
	previous := p[len(p)-1]
	current := p[0]

	/*
		When removing a vertex, we check the height of the triangle of the area
		being removed from the original polygon by the simplification. However,
		when consecutively removing multiple vertices the height of the previously
		removed vertices w.r.t. the shortcut path changes.
		In order to not recompute the new height value of previously removed
		vertices we compute the height of a representative triangle, which covers
		the same amount of area as the area being cut off. We use the Shoelace
		formula to accumulate the area under the removed segments. This works by
		computing the area in a 'fan' where each of the blades of the fan go from
		the origin to one of the segments. While removing vertices the area in
		this fan accumulates. By subtracting the area of the blade connected to
		the shortcutting segment we obtain the total area of the cutoff region.
		From this area we compute the height of the represenatative triangle
		using the standard formula for a triangle area: A = .5*b*h
	*/

	// Twice the Shoelace formula for area of polygon per line segment.
	areaRemoved := previous.X()*current.Y() - previous.Y()*current.X()

	for i := 0; i < len(p); i++ {
		current = p[i%len(p)]

		// Check if the accumulated area doesn't exceed the maximum.
		var next MicroPoint

		switch {
		case i+1 < len(p):
			next = p[i+1]

		// don't spill over if the [next] vertex will then be equal to [previous]
		case i+1 == len(p) && len(newPath) > 1:
			next = newPath[0] // Spill over to new polygon for checking removed area.

		default:
			next = p[(i+1)%len(p)]
		}

		// twice the Shoelace formula for area of polygon per line segment.
		areaRemoveNext := current.X()*next.Y() - current.Y()*next.X()

		// area between the origin and the shortcutting segment
		negativeAreaClosing := next.X()*previous.Y() - next.Y()*previous.X()

		areaRemoved += areaRemoveNext

		length2 := current.Sub(previous).Size2()
		nextLength2 := current.Sub(next).Size2()

		// close the shortcut area polygon
		areaRemovedSoFar := areaRemoved + negativeAreaClosing

		baseLength2 := next.Sub(previous).Size2()

		// Two line segments form a line back and forth with no area.
		if baseLength2 == 0 {
			continue // Remove the vertex.
		}

		// We want to check if the height of the triangle formed by previous, current and next vertices is less than allowedErrorDistanceSquared.
		// 1/2 L = A           [actual area is half of the computed shoelace value] // Shoelace formula is .5*(...) , but we simplify the computation and take out the .5
		// A = 1/2 * b * h     [triangle area formula]
		// L = b * h           [apply above two and take out the 1/2]
		// h = L / b           [divide by b]
		// h^2 = (L / b)^2     [square it]
		// h^2 = L^2 / b^2     [factor the divisor]
		height2 := areaRemovedSoFar * areaRemovedSoFar / baseLength2
		if (height2 <= 25 && //Almost exactly collinear (barring rounding errors).
			PerpendicularDistance2(current, previous, next) <= 25) ||
			(length2 < smallestLineSegmentSquared &&
				nextLength2 < smallestLineSegmentSquared && // segments are small
				height2 <= allowedErrorDistanceSquared) { // removing the vertex doesn't introduce too much error.

			continue // удаляем вершину
		}

		// не удаляем вершину

		// чтобы на следующей итерации это была площадь между началом координат, [previous] и [current]
		areaRemoved = areaRemoveNext
		previous = current // Обратите внимание, что "previous" обновляется только если мы не удаляем вершину.
		newPath = append(newPath, current)
	}
	return newPath
}

// Bounds вычисляет ограничивающий прямоугольник пути
// Возвращаемые точки - это min-X-Y-Point и max-X-Y-Point.
func (p Path) Bounds() (MicroPoint, MicroPoint) {
	if len(p) == 0 {
		return NewMicroPoint(0, 0), NewMicroPoint(0, 0)
	}

	minX := MaxMicrometer
	minY := MaxMicrometer

	maxX := MinMicrometer
	maxY := MinMicrometer

	for _, point := range p {
		if point.X() < minX {
			minX = point.X()
		}
		if point.X() > maxX {
			maxX = point.X()
		}

		if point.Y() < minY {
			minY = point.Y()
		}
		if point.Y() > maxY {
			maxY = point.Y()
		}
	}

	return NewMicroPoint(minX, minY), NewMicroPoint(maxX, maxY)
}

// Rotate поворачивает все точки вокруг (0|0) на заданный угол в градусах.
func (p Path) Rotate(degree float64) {
	if degree == 0 {
		return
	}

	for i, point := range p {
		p[i] = point.Rotate(degree)
	}
}

func (p Path) Take(i int) (x, y float64) {
	point := p[i]
	return float64(point.X()), float64(point.Y())
}

func (p Path) Len() int {
	return len(p)
}

func (p Path) Swap(i, j int) {
	p[j], p[i] = p[i], p[j]
}

func (p Path) Slice(i, j int) go_convex_hull_2d.Interface {
	return p[i:j]
}

// Paths представляет группу путей (Path).
type Paths []Path

// Bounds вычисляет ограничивающий прямоугольник всех путей
// Возвращаемые точки - это min-X-Y-Point и max-X-Y-Point.
func (p Paths) Bounds() (MicroPoint, MicroPoint) {
	if len(p) == 0 {
		return NewMicroPoint(0, 0), NewMicroPoint(0, 0)
	}

	minX := MaxMicrometer
	minY := MaxMicrometer

	maxX := MinMicrometer
	maxY := MinMicrometer

	// возвращаем 0, 0, 0, 0 если всё пусто
	any := false
	for _, path := range p {
		for _, point := range path {
			any = true
			if point.X() < minX {
				minX = point.X()
			}
			if point.X() > maxX {
				maxX = point.X()
			}

			if point.Y() < minY {
				minY = point.Y()
			}
			if point.Y() > maxY {
				maxY = point.Y()
			}
		}
	}

	if !any {
		return NewMicroPoint(0, 0), NewMicroPoint(0, 0)
	}

	return NewMicroPoint(minX, minY), NewMicroPoint(maxX, maxY)
}

// Rotate поворачивает все точки вокруг (0|0) на заданный угол в градусах.
func (p Paths) Rotate(degree float64) {
	for _, path := range p {
		path.Rotate(degree)
	}
}

// LayerPart представляет одну часть слоя.
// Состоит из контура и может иметь несколько отверстий
// Некоторые реализации могут также предоставлять для него атрибуты.
type LayerPart interface {
	Outline() Path
	Holes() Paths

	// Attributes могут быть любыми дополнительными данными, на которые ссылается ключ.
	// Обратите внимание, что вы должны знать, какой тип имеет атрибут, чтобы
	// использовать правильное приведение типов.
	//
	// Если реализация не поддерживает атрибуты, она должна вернуть nil.
	// Если реализация поддерживает атрибуты, но их нет, она должна вернуть пустую карту.
	Attributes() map[string]interface{}
}

// Layer представляет один слой, который может состоять из нескольких полигонов.
// Эти полигоны могут состоять из нескольких путей, некоторые из которых просто представляют отверстия.
// Отверстия должны быть по часовой стрелке, а контуры - против часовой стрелки.
type Layer interface {
	Polygons() Paths
}

// PartitionedLayer представляет один слой с разделенными частями слоя.
// В отличие от интерфейса Layer, этот содержит уже обработанные
// полигоны в виде LayerParts.
type PartitionedLayer interface {
	LayerParts() []LayerPart

	// Attributes могут быть любыми дополнительными данными, на которые ссылается ключ.
	// Обратите внимание, что вы должны знать, какой тип имеет атрибут, чтобы
	// использовать правильное приведение типов.
	//
	// Если реализация не поддерживает атрибуты, она должна вернуть nil.
	// Если реализация поддерживает атрибуты, но их нет, она должна вернуть пустую карту.
	Attributes() map[string]interface{}

	// Bounds возвращает минимальную и максимальную точки, которые определяют ограничивающий прямоугольник.
	Bounds() (MicroPoint, MicroPoint)
}

// basicLayerPart - это простейшая реализация LayerPart.
// Содержит один контур и несколько путей-отверстий.
// Вы можете предполагать, что все пути являются замкнутыми полигонами.
// (Если экземпляр создан MetaSlicer...)
type basicLayerPart struct {
	outline Path
	holes   Paths
}

// NewBasicLayerPart returns a new, simple LayerPart.
func NewBasicLayerPart(outline Path, holes Paths) LayerPart {
	return basicLayerPart{
		outline: outline,
		holes:   holes,
	}
}

func (l basicLayerPart) Outline() Path {
	return l.outline
}

func (l basicLayerPart) Holes() Paths {
	return l.holes
}

func (l basicLayerPart) Attributes() map[string]interface{} {
	return nil
}

type partitionedLayer struct {
	parts []LayerPart
}

func NewPartitionedLayer(parts []LayerPart) PartitionedLayer {
	return partitionedLayer{
		parts: parts,
	}
}

func (p partitionedLayer) LayerParts() []LayerPart {
	return p.parts
}

func (p partitionedLayer) Attributes() map[string]interface{} {
	return nil
}

func (p partitionedLayer) Bounds() (MicroPoint, MicroPoint) {
	paths := Paths{}
	for _, p := range p.LayerParts() {
		paths = append(paths, p.Outline())
	}

	return paths.Bounds()
}
