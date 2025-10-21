// Этот файл предоставляет некоторые типы, которые состоят из нескольких значений Micrometer.
// Эти типы могут представлять точки или векторы.

package data

import (
	"math"
)

// MicroVec3 представляет точку в 3D пространстве
// которая находится в сетке микрометров.
// Значение 1 представляет 0.001 мм.
// Микро векторы используются как можно раньше, чтобы избежать ошибок округления
// потому что тип данных Micrometer использует целые числа.
type MicroVec3 interface {
	X() Micrometer
	Y() Micrometer
	Z() Micrometer

	SetX(x Micrometer)
	SetY(y Micrometer)
	SetZ(z Micrometer)

	// PointXY возвращает новую точку только с координатами x и y вектора.
	PointXY() MicroPoint

	// Add возвращает новый вектор, который является суммой векторов. (this + vec)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Add(vec MicroVec3) MicroVec3

	// Sub возвращает новый вектор, который является разностью векторов. (this - vec)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Sub(vec MicroVec3) MicroVec3

	// Mul возвращает новый вектор, который является умножением на данное значение. (this * value)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Mul(value Micrometer) MicroVec3

	// Div возвращает новый вектор, который является делением на данное значение. (this / value)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Div(value Micrometer) MicroVec3

	Max() Micrometer

	// ShorterThanOrEqual проверяет, помещается ли длина вектора в заданную длину.
	// Возвращает true, если длина вектора <= заданной длины.
	ShorterThanOrEqual(length Micrometer) bool

	// Size2 возвращает длину вектора^2.
	//
	// Используйте это когда возможно, так как может быть быстрее чем Size().
	Size2() Micrometer

	// Size возвращает длину вектора.
	//
	// Используйте Size2() когда возможно, так как может быть быстрее чем Size().
	Size() Micrometer

	// Copy возвращает полностью новую копию вектора.
	Copy() MicroVec3

	// String реализует интерфейс value, необходимый для опций.
	String() string
	// Set реализует интерфейс value, необходимый для опций.
	Set(s string) error
	// Type реализует интерфейс value, необходимый для опций.
	Type() string
}

// microVec3 реализует MicroVec3
type microVec3 struct {
	x, y, z Micrometer
}

// NewMicroVec3 возвращает новый вектор в 3D пространстве в сетке размером 1 микрометр.
func NewMicroVec3(x Micrometer, y Micrometer, z Micrometer) MicroVec3 {
	return &microVec3{
		x: x,
		y: y,
		z: z,
	}
}

func Max(a, b Micrometer) Micrometer {
	if a > b {
		return a
	}
	return b
}

func Min(a, b Micrometer) Micrometer {
	if a < b {
		return a
	}
	return b
}

func (v *microVec3) X() Micrometer {
	return v.x
}

func (v *microVec3) Y() Micrometer {
	return v.y
}

func (v *microVec3) Z() Micrometer {
	return v.z
}

func (v *microVec3) SetX(x Micrometer) {
	v.x = x
}

func (v *microVec3) SetY(y Micrometer) {
	v.y = y
}

func (v *microVec3) SetZ(z Micrometer) {
	v.z = z
}

func (v *microVec3) PointXY() MicroPoint {
	return &microPoint{
		x: v.x,
		y: v.y,
	}
}

func (v *microVec3) Add(vec MicroVec3) MicroVec3 {
	result := v.Copy()
	result.SetX(result.X() + vec.X())
	result.SetY(result.Y() + vec.Y())
	result.SetZ(result.Z() + vec.Z())
	return result
}

func (v *microVec3) Sub(vec MicroVec3) MicroVec3 {
	result := v.Copy()
	result.SetX(result.X() - vec.X())
	result.SetY(result.Y() - vec.Y())
	result.SetZ(result.Z() - vec.Z())
	return result
}

func (v *microVec3) Mul(value Micrometer) MicroVec3 {
	result := v.Copy()
	result.SetX(result.X() * value)
	result.SetY(result.Y() * value)
	result.SetZ(result.Z() * value)
	return result
}

func (v *microVec3) Div(value Micrometer) MicroVec3 {
	result := v.Copy()
	result.SetX(result.X() / value)
	result.SetY(result.Y() / value)
	result.SetZ(result.Z() / value)
	return result
}

func (v *microVec3) Max() Micrometer {
	if v.x > v.y && v.x > v.z {
		return v.x
	}
	if v.y > v.z {
		return v.y
	}
	return v.z
}

func (v *microVec3) ShorterThanOrEqual(length Micrometer) bool {
	return v.Size2() <= length*length
}

func (v *microVec3) Size2() Micrometer {
	return v.x*v.x + v.y*v.y + v.z*v.z
}

func (v *microVec3) Size() Micrometer {
	return Micrometer(math.Sqrt(float64(v.Size2())))
}

func (v *microVec3) Copy() MicroVec3 {
	return &microVec3{
		x: v.x,
		y: v.y,
		z: v.z,
	}
}

// MicroPoint представляет точку в 2D пространстве
// которая находится в сетке размером 1 микрометр.
type MicroPoint interface {
	X() Micrometer
	Y() Micrometer

	SetX(x Micrometer)
	SetY(y Micrometer)

	// Add возвращает новый вектор, который является суммой векторов. (this + vec)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Add(vec MicroPoint) MicroPoint

	// Sub возвращает новый вектор, который является разностью векторов. (this - vec)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Sub(vec MicroPoint) MicroPoint

	// Mul возвращает новый вектор, который является умножением на данное значение. (this * value)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Mul(value Micrometer) MicroPoint

	// Div возвращает новый вектор, который является делением на данное значение. (this / value)
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Div(value Micrometer) MicroPoint

	// Rotate возвращает новый вектор, повернутый вокруг (0|0) на заданное значение в градусах.
	//
	// По соглашению не должен изменять экземпляр, а вместо этого возвращать новую копию.
	Rotate(degree float64) MicroPoint

	// ShorterThanOrEqual проверяет, помещается ли длина вектора в заданную длину.
	// Возвращает true, если длина вектора <= заданной длины.
	ShorterThanOrEqual(length Micrometer) bool

	// Size2 возвращает длину вектора^2.
	//
	// Используйте это когда возможно, так как может быть быстрее чем Size().
	Size2() Micrometer

	// Size возвращает длину вектора.
	//
	// Используйте Size2() когда возможно, так как может быть быстрее чем Size().
	Size() Micrometer

	// SizeMM возвращает длину вектора в мм.
	SizeMM() Millimeter

	// Copy возвращает полностью новую копию вектора.
	Copy() MicroPoint
}

// microPoint реализует MicroPoint
type microPoint struct {
	x, y Micrometer
}

func NewMicroPoint(x, y Micrometer) MicroPoint {
	return &microPoint{
		x, y,
	}
}

func (p *microPoint) X() Micrometer {
	return p.x
}

func (p *microPoint) Y() Micrometer {
	return p.y
}

func (p *microPoint) SetX(x Micrometer) {
	p.x = x
}

func (p *microPoint) SetY(y Micrometer) {
	p.y = y
}

func (p *microPoint) Add(p2 MicroPoint) MicroPoint {
	result := p.Copy()
	result.SetX(result.X() + p2.X())
	result.SetY(result.Y() + p2.Y())
	return result
}

func (p *microPoint) Sub(p2 MicroPoint) MicroPoint {
	result := p.Copy()
	result.SetX(result.X() - p2.X())
	result.SetY(result.Y() - p2.Y())
	return result
}

func (p *microPoint) Mul(value Micrometer) MicroPoint {
	result := p.Copy()
	result.SetX(result.X() * value)
	result.SetY(result.Y() * value)
	return result
}

func (p *microPoint) Div(value Micrometer) MicroPoint {
	result := p.Copy()
	result.SetX(result.X() / value)
	result.SetY(result.Y() / value)
	return result
}

func (p *microPoint) Rotate(degree float64) MicroPoint {
	rad := ToRadians(degree)
	sin := math.Sin(rad)
	cos := math.Cos(rad)

	result := p.Copy()
	result.SetX(Micrometer(math.RoundToEven(float64(p.x)*cos - float64(p.y)*sin)))
	result.SetY(Micrometer(math.RoundToEven(float64(p.x)*sin + float64(p.y)*cos)))
	return result
}

// ShorterThanOrEqual просто проверяет, меньше ли заданная длина, чем
// длина вектора на данный момент.
// Эта реализация сначала пробует более производительный способ, прежде чем фактически вычислять размер
func (p *microPoint) ShorterThanOrEqual(length Micrometer) bool {
	if p.x > length || p.x < -length ||
		p.y > length || p.y < -length {
		return false
	}

	return p.Size2() <= length*length
}

func (p *microPoint) Size2() Micrometer {
	return p.x*p.x + p.y*p.y
}

func (p *microPoint) Size() Micrometer {
	return Micrometer(math.Sqrt(float64(p.Size2())))
}

func (p *microPoint) SizeMM() Millimeter {
	x := p.x.ToMillimeter()
	y := p.y.ToMillimeter()
	return Millimeter(math.Sqrt(float64(x*x + y*y)))
}

func (p *microPoint) Copy() MicroPoint {
	return &microPoint{
		p.x, p.y,
	}
}
