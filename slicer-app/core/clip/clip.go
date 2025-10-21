// Package clip предоставляет всё необходимое для вычисления и изменения полигонов.
// Внешняя библиотека clipper должна использоваться только внутри этого пакета.
package clip

import (
	"metaslicer.local/core/data"

	goconvexhull2d "github.com/furstenheim/go-convex-hull-2d"
	clipper "metaslicer.local/clipper"
)

// Pattern - это интерфейс для всех типов заполнения, которые могут использоваться для заполнения частей слоя.
type Pattern interface {
	// Fill заполняет данную часть.
	// Возвращает финальный паттерн заполнения.
	Fill(layerNr int, part data.LayerPart) (data.Paths, error)
}

// OffsetResult построен следующим образом: [partNr][insetNr][insetPartsNr]data.LayerPart
//
//   - partNr - номер части из входного слоя.
//   - insetNr - номер инсета (если количество инсетов 5, то содержит 5 инсетов, где 0 - внешний)
//   - insetPartsNr: Если инсет одной линии приводит к нескольким полигонам, а не только одному, это заполняется ими.
//     For example if this polygon is inset (by one inset):
//     ---------------------|    |-----------|
//     |                    |    |           |
//     |                    |----|           |
//     |                                     |
//     |                                     |
//     ---------------------------------------
//     It results in this: (the line is partNr 1, insetNr 1 and insetPartsNr 1)
//     ---------------------|    |-----------|
//     |11111111111111111111|    |11111111111|
//     |1                  1|----|1         1|
//     |1                  11111111         1|
//     |1111111111111111111111111111111111111|
//     ---------------------------------------
//     If it is inset by another line the new resulting 2 lines are
//     partNr 1, insetNr 2 and insetPartsNr 1 (left circle of 2ers)
//     and
//     partNr 1, insetNr 2 and insetPartsNr 2 (right circle of 2ers)
//     ---------------------|    |-----------|
//     |11111111111111111111|    |11111111111|
//     |12222222222222222221|----|12222222221|
//     |1222222222222222222111111112222222221|
//     |1111111111111111111111111111111111111|
//     ---------------------------------------
type OffsetResult [][][]data.LayerPart

func (or OffsetResult) ToOneDimension() []data.LayerPart {
	var result []data.LayerPart

	for _, part := range or {
		for _, inset := range part {
			result = append(result, inset...)
		}
	}

	return result
}

// ForEach проходит по всем элементам и вызывает callback cb для каждого элемента.
// Если callback возвращает true, цикл останавливается и ForEach немедленно завершается.
func (or OffsetResult) ForEach(cb func(part data.LayerPart, partNr, insetNr, insetPartsNr int) (doBreak bool)) {
	for partNr, part := range or {
		for insetNr, inset := range part {
			for insetPartsNr, insetParts := range inset {
				if cb(insetParts, partNr, insetNr, insetPartsNr) {
					return
				}
			}
		}
	}
}

// Clipper - это интерфейс, который предоставляет методы, необходимые MetaSlicer для обрезки и изменения полигонов.
type Clipper interface {
	// GenerateLayerParts разбивает весь слой на несколько частей.
	// Каждая из них описывает полигон с отверстиями.
	GenerateLayerParts(l data.Layer) (data.PartitionedLayer, bool)

	// InsetLayer возвращает все новые пути, сгенерированные инсетом всех частей слоя.
	// Если нужно сделать экс-сет, просто предоставьте отрицательное смещение.
	// InitialOffset используется для первого инсета, чтобы первый инсет мог быть чуть больше или меньше смещен.
	InsetLayer(layer []data.LayerPart, offset data.Micrometer, insetCount int, initialOffset data.Micrometer) OffsetResult

	// Inset делает инсет заданной части слоя.
	// Результат построен следующим образом: [insetNr][insetParts]data.LayerPart
	// См. также OffsetResult для более подробного описания.
	//
	// Если нужно сделать экс-сет, просто предоставьте отрицательное смещение.
	// InitialOffset используется для первого инсета, чтобы первый инсет мог быть чуть больше или меньше смещен.
	Inset(part data.LayerPart, offset data.Micrometer, insetCount int, initialOffset data.Micrometer) [][]data.LayerPart

	// Difference вычисляет разницу между частями и частями toRemove.
	// Возвращает результат как новый срез частей слоя.
	Difference(parts []data.LayerPart, toRemove []data.LayerPart) (clippedParts []data.LayerPart, ok bool)

	// Intersection вычисляет пересечение между частями и частями toIntersect.
	// Возвращает результат как новый срез частей слоя.
	Intersection(parts []data.LayerPart, toIntersect []data.LayerPart) (clippedParts []data.LayerPart, ok bool)

	// Union вычисляет объединение частей и частей toMerge.
	// Возвращает результат как новый срез частей слоя.
	Union(parts []data.LayerPart, toIntersect []data.LayerPart) (clippedParts []data.LayerPart, ok bool)

	// IsCrossingPerimeter проверяет, пересекает ли заданная линия любой периметр заданных частей. Если да, результат true.
	IsCrossingPerimeter(parts []data.LayerPart, line data.Path) (result, ok bool)

	// Hull генерирует контур вокруг всех LayerParts.
	Hull(parts []data.LayerPart) (hull data.Path, ok bool)

	// TopLevelPolygons возвращает только полигоны, которые находятся на верхнем уровне.
	// это означает, что если есть 3 (1, 2, 3) полигона и один из них (3) находится внутри другого (2):
	// #########   ##############
	// #   1   #   #      2     #
	// #       #   #    +++++   #
	// #       #   #    + 3 +   #
	// #       #   #    +++++   #
	// #       #   #            #
	// #########   ##############
	//
	// То полигоны верхнего уровня - это только 1 и 2.
	// Это также верно, если полигоны вложены еще глубже.
	//
	// Проверяются и возвращаются только контуры, отверстия LayerParts игнорируются!
	TopLevelPolygons(parts []data.LayerPart) (topLevel data.Paths, ok bool)
}

// clipperClipper реализует Clipper используя внешнюю библиотеку clipper.
type clipperClipper struct{}

// NewClipper возвращает новый экземпляр Clipper для полигонов.
func NewClipper() Clipper {
	return &clipperClipper{}
}

// clipperPoint конвертирует представление точки MetaSlicer в
// представление, которое используется внешней библиотекой clipper.
func clipperPoint(p data.MicroPoint) *clipper.IntPoint {
	return &clipper.IntPoint{
		X: clipper.CInt(p.X()),
		Y: clipper.CInt(p.Y()),
	}
}

// clipperPaths конвертирует представление Paths MetaSlicer в
// представление, которое используется внешней библиотекой clipper.
func clipperPaths(p data.Paths) clipper.Paths {
	result := make(clipper.Paths, len(p))
	for i, path := range p {
		result[i] = clipperPath(path)
	}

	return result
}

// clipperPath конвертирует представление Path MetaSlicer в
// представление, которое используется внешней библиотекой clipper.
func clipperPath(p data.Path) clipper.Path {
	result := make(clipper.Path, len(p))
	for i, point := range p {
		result[i] = clipperPoint(point)
	}

	return result
}

// microPoint конвертирует представление точки внешней библиотеки clipper в
// представление, которое используется MetaSlicer.
func microPoint(p *clipper.IntPoint) data.MicroPoint {
	return data.NewMicroPoint(data.Micrometer(p.X), data.Micrometer(p.Y))
}

// microPath конвертирует представление пути внешней библиотеки clipper в
// представление, которое используется MetaSlicer.
// Параметр simplify включает упрощение пути с использованием
// стандартных настроек упрощения.
func microPath(p clipper.Path, simplify bool) data.Path {
	result := make(data.Path, len(p))
	for i, point := range p {
		result[i] = microPoint(point)
	}

	if simplify {
		return result.Simplify(-1, -1)
	}
	return result
}

// microPaths конвертирует представление путей внешней библиотеки clipper в
// представление, которое используется MetaSlicer.
// Параметр simplify включает упрощение путей с использованием
// стандартных настроек упрощения.
func microPaths(p clipper.Paths, simplify bool) data.Paths {
	result := make(data.Paths, len(p))
	for i, path := range p {
		result[i] = microPath(path, simplify)
	}
	return result
}

func (c clipperClipper) GenerateLayerParts(l data.Layer) (data.PartitionedLayer, bool) {
	polyList := clipper.Paths{}
	// Конвертируем все полигоны в полигоны clipper
	for _, layerPolygon := range l.Polygons() {
		polyList = append(polyList, clipperPath(layerPolygon.Simplify(-1, -1)))
	}

	if len(polyList) == 0 {
		return data.NewPartitionedLayer([]data.LayerPart{}), true
	}

	cl := clipper.NewClipper(clipper.IoNone)
	cl.AddPaths(polyList, clipper.PtSubject, true)
	resultPolys, ok := cl.Execute2(clipper.CtUnion, clipper.PftEvenOdd, clipper.PftEvenOdd)
	if !ok {
		return nil, false
	}

	return data.NewPartitionedLayer(polyTreeToLayerParts(resultPolys)), true
}

// polyTreeToLayerParts создает части слоя из дерева полигонов (результат Execute2 clipper).
func polyTreeToLayerParts(tree *clipper.PolyTree) []data.LayerPart {
	var layerParts []data.LayerPart

	var polysForNextRound []*clipper.PolyNode

	for _, c := range tree.Childs() {
		polysForNextRound = append(polysForNextRound, c)
	}
	for {
		if polysForNextRound == nil {
			break
		}
		thisRound := polysForNextRound
		polysForNextRound = nil

		for _, p := range thisRound {
			var holes data.Paths

			for _, child := range p.Childs() {
				// TODO: simplify, yes / no ??
				holes = append(holes, microPath(child.Contour(), false))
				for _, c := range child.Childs() {
					polysForNextRound = append(polysForNextRound, c)
				}
			}

			// TODO: simplify, yes / no ??
			layerParts = append(layerParts, data.NewBasicLayerPart(microPath(p.Contour(), false), holes))
		}
	}

	return layerParts
}

func (c clipperClipper) InsetLayer(layer []data.LayerPart, offset data.Micrometer, insetCount int, initialOffset data.Micrometer) OffsetResult {
	var result OffsetResult
	for _, part := range layer {
		result = append(result, c.Inset(part, offset, insetCount, initialOffset))
	}

	return result
}

func (c clipperClipper) Inset(part data.LayerPart, offset data.Micrometer, insetCount int, initialOffset data.Micrometer) [][]data.LayerPart {
	var insets [][]data.LayerPart

	co := clipper.NewClipperOffset()

	currentOffset := float64(initialOffset)

	for insetNr := 0; insetNr < insetCount; insetNr++ {
		// Инсеты для контура
		co.Clear()
		co.AddPaths(clipperPaths(data.Paths{part.Outline()}), clipper.JtSquare, clipper.EtClosedPolygon)
		co.AddPaths(clipperPaths(part.Holes()), clipper.JtSquare, clipper.EtClosedPolygon)

		co.MiterLimit = 2
		allNewInsets := co.Execute2(currentOffset)
		insets = append(insets, polyTreeToLayerParts(allNewInsets))

		currentOffset += float64(-int(offset))
	}

	return insets
}

func (c clipperClipper) Difference(parts []data.LayerPart, toRemove []data.LayerPart) (clippedParts []data.LayerPart, ok bool) {
	return c.runClipper(clipper.CtDifference, parts, toRemove)
}

func (c clipperClipper) Intersection(parts []data.LayerPart, toIntersect []data.LayerPart) (clippedParts []data.LayerPart, ok bool) {
	return c.runClipper(clipper.CtIntersection, parts, toIntersect)
}

func (c clipperClipper) Union(parts []data.LayerPart, toMerge []data.LayerPart) (clippedParts []data.LayerPart, ok bool) {
	return c.runClipper(clipper.CtUnion, parts, toMerge)
}

func (c clipperClipper) runClipper(clipType clipper.ClipType, parts []data.LayerPart, toClip []data.LayerPart) (clippedParts []data.LayerPart, ok bool) {
	if parts == nil && toClip == nil {
		return nil, true
	}

	cl := clipper.NewClipper(clipper.IoNone)
	for _, part := range parts {
		cl.AddPath(clipperPath(part.Outline()), clipper.PtSubject, true)
		cl.AddPaths(clipperPaths(part.Holes()), clipper.PtSubject, true)
	}

	for _, intersect := range toClip {
		cl.AddPath(clipperPath(intersect.Outline()), clipper.PtClip, true)
		cl.AddPaths(clipperPaths(intersect.Holes()), clipper.PtClip, true)
	}

	tree, ok := cl.Execute2(clipType, clipper.PftEvenOdd, clipper.PftEvenOdd)

	if !ok {
		return nil, ok
	}
	return polyTreeToLayerParts(tree), ok
}

func (c clipperClipper) IsCrossingPerimeter(parts []data.LayerPart, line data.Path) (result, ok bool) {
	// TODO: Есть ли более производительный способ определить это?
	cl := clipper.NewClipper(clipper.IoReverseSolution) // инверсное решение, так что это по сути LINE - PARTS

	for _, part := range parts {
		cl.AddPaths(clipperPaths(part.Holes()), clipper.PtClip, true)
		cl.AddPath(clipperPath(part.Outline()), clipper.PtClip, true)
	}

	cl.AddPath(clipperPath(line), clipper.PtSubject, false)

	// Вычисляем разницу частей и линии, затем смотрим, содержит ли (инвертированный) результат любой оставшийся путь, который был бы линией вне частей.
	// Если осталась любая часть, линия пересекла периметр.
	tree, ok := cl.Execute2(clipper.CtDifference, clipper.PftEvenOdd, clipper.PftEvenOdd)

	if !ok {
		return false, ok
	}

	return tree.Total() > 0, true
}

func (c clipperClipper) Hull(parts []data.LayerPart) (hull data.Path, ok bool) {
	var allPoints data.Path
	for _, part := range parts {
		allPoints = append(allPoints, part.Outline()...)
	}

	convexHull := goconvexhull2d.New(allPoints)

	hullPath, ok := convexHull.(data.Path)
	if !ok {
		return nil, ok
	}
	return hullPath, true
}

func (c clipperClipper) TopLevelPolygons(parts []data.LayerPart) (topLevel data.Paths, ok bool) {
	cl := clipper.NewClipper(clipper.IoNone)

	for _, part := range parts {
		cl.AddPath(clipperPath(part.Outline()), clipper.PtSubject, true)
	}

	// Это просто фиктивный вызов Execute2, так как я не нашел другого способа получить дерево из clipper...
	tree, ok := cl.Execute2(clipper.CtUnion, clipper.PftEvenOdd, clipper.PftEvenOdd)
	if !ok {
		return nil, false
	}

	for _, child := range tree.Childs() {
		topLevel = append(topLevel, microPath(child.Contour(), false))
	}

	return topLevel, true
}
