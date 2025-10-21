// Package data содержит базовые структуры данных и интерфейсы, используемые MetaSlicer.
package data

import (
	"math"
)

// Millimeter представляет значение в мм
// Не должен использоваться для вычислений, конвертируйте в микрометры
// используя ToMicrometer() перед вычислениями, чтобы предотвратить ошибки округления
// из-за типа float.
type Millimeter float32

func (m Millimeter) ToMicrometer() Micrometer {
	return Micrometer(math.RoundToEven(float64(m * 1000)))
}

// Micrometer представляет значение в 0.001 мм
type Micrometer int64

const MaxMicrometer = Micrometer(math.MaxInt64)
const MinMicrometer = Micrometer(math.MinInt64)

func (m Micrometer) ToMillimeter() Millimeter {
	return Millimeter(float64(m) / 1000)
}
