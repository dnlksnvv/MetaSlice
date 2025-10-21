package slicer

import (
	"metaslicer.local/core/data"
)

// segment - это линия, определённая двумя точками.
type segment struct {
	start, end data.MicroPoint

	// faceIndex - это грань, к которой принадлежит этот сегмент.
	faceIndex      int
	addedToPolygon bool
}

// SliceFace генерирует 2D срез из треугольника на определённой z.
// Треугольник определён тремя точками.
func SliceFace(z data.Micrometer, p0, p1, p2 data.MicroVec3) *segment {
	seg := &segment{
		start: data.NewMicroPoint(
			p0.X()+(p1.X()-p0.X())*(z-p0.Z())/(p1.Z()-p0.Z()),
			p0.Y()+(p1.Y()-p0.Y())*(z-p0.Z())/(p1.Z()-p0.Z()),
		),

		end: data.NewMicroPoint(
			p0.X()+(p2.X()-p0.X())*(z-p0.Z())/(p2.Z()-p0.Z()),
			p0.Y()+(p2.Y()-p0.Y())*(z-p0.Z())/(p2.Z()-p0.Z()),
		),
	}
	return seg
}
