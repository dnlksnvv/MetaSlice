package optimizer

import (
	"metaslicer.local/core/data"
)

// point - это простая точка вместе
// со всеми индексами граней, к которым она принадлежит
type point struct {
	pos         data.MicroVec3
	faceIndices []int
}
