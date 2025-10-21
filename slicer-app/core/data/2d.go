// Этот файл предоставляет базовые вспомогательные функции для вычислений 2d векторов.

package data

import "math"

// DotProduct вычисляет скалярное произведение двух точек
func DotProduct(a, b MicroPoint) Micrometer {
	return a.X()*b.X() + a.Y()*b.Y()
}

// PerpendicularDistance2 вычисляет (перпендикулярное расстояние)^2 от точки до линии
func PerpendicularDistance2(a, b, point MicroPoint) Micrometer {
	//  x.......a------------b
	//  :
	//  :
	//  p
	// возвращает px_size
	vecAB := b.Sub(a)
	vecAP := point.Sub(a)

	if vecAB.Size2() == 0 {
		return vecAP.Size2() // предполагаем перпендикулярную линию к p
	}

	dotProduct := DotProduct(vecAB, vecAP)
	axSize2 := dotProduct * dotProduct / vecAB.Size2()
	return Max(0, vecAP.Size2()-axSize2)
}

// douglasPeucker принимает список точек и epsilon как порог, упрощает путь путем удаления
// точек, которые не проходят пороговые значения.
func douglasPeucker(points Path, ep Micrometer, depth int) Path {
	// Проверяем глубину, чтобы избежать переполнения стека на некоторых моделях
	// TODO: В настоящее время я не знаю другого способа избежать переполнения стека (кроме отказа от рекурсии, см. todo ниже)
	// 		 Пока это нормально...
	if len(points) <= 2 || depth >= 200 {
		return points
	}

	idx, maxDist := seekMostDistantPoint(points[0], points[len(points)-1], points)
	if maxDist >= ep {
		// TODO: проверить, возможна ли реализация без рекурсии и более ли она производительна
		left := douglasPeucker(points[:idx+1], ep, depth+1)
		right := douglasPeucker(points[idx:], ep, depth+1)
		return append(left[:len(left)-1], right...)
	}

	// Если самая дальняя точка не проходит тест порога, то просто возвращаем две точки
	return Path{points[0], points[len(points)-1]}
}

func seekMostDistantPoint(p1 MicroPoint, p2 MicroPoint, points Path) (idx int, maxDist Micrometer) {
	for i := 0; i < len(points); i++ {

		d := PerpendicularDistance2(p1, p2, points[i])
		if d > maxDist*maxDist {
			maxDist = d
			idx = i
		}
	}

	return idx, maxDist
}

// DouglasPeucker - это алгоритм для упрощения / сглаживания полигонов путем удаления некоторых точек.
// см. https://en.wikipedia.org/wiki/Ramer%E2%80%93Douglas%E2%80%93Peucker_algorithm
func DouglasPeucker(points Path, epsilon Micrometer) Path {
	if epsilon == -1 {
		// TODO: Это значение может потребовать оптимизации
		epsilon = 70
	}
	return douglasPeucker(points, epsilon, 0)
}

func ToRadians(angle float64) float64 {
	return angle * (math.Pi / 180)
}
