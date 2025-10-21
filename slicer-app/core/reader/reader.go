package reader

import (
	"errors"
	"os"

	"github.com/hschendel/stl"
	"metaslicer.local/core/data"
	"metaslicer.local/core/handler"
)

// face - это 3D треугольная грань, определённая тремя 3D векторами.
type face struct {
	vectors [3]data.MicroVec3
}

func (f face) Points() [3]data.MicroVec3 {
	return f.vectors
}

type Model struct {
	faces []data.Face
}

func (m *Model) SetName(name string) {
	// пока не используется
	return
}

func (m *Model) SetBinaryHeader(header []byte) {
	// пока не используется
	return
}

func (m *Model) SetASCII(isASCII bool) {
	// пока не используется
	return
}

func (m *Model) SetTriangleCount(n uint32) {
	// пока не используется
	return
}

func (m *Model) AppendTriangle(t stl.Triangle) {
	m.faces = append(m.faces, stlTriangleToFace(t))
}

func newModel(faces []data.Face) data.Model {
	return &Model{
		faces: faces,
	}
}

func (m Model) FaceCount() int {
	return len(m.faces)
}

func (m Model) Face(index int) data.Face {
	return m.faces[index]
}

func (m Model) Min() data.MicroVec3 {
	ret := m.faces[0].Points()[0].Copy()

	for _, face := range m.faces {
		for _, vertice := range face.Points() {
			if ret.X() > vertice.X() {
				ret.SetX(vertice.X())
			}

			if ret.Y() > vertice.Y() {
				ret.SetY(vertice.Y())
			}

			if ret.Z() > vertice.Z() {
				ret.SetZ(vertice.Z())
			}
		}
	}

	return ret
}

func (m Model) Max() data.MicroVec3 {
	ret := m.faces[0].Points()[0].Copy()

	for _, face := range m.faces {
		for _, vertice := range face.Points() {
			if ret.X() < vertice.X() {
				ret.SetX(vertice.X())
			}

			if ret.Y() < vertice.Y() {
				ret.SetY(vertice.Y())
			}

			if ret.Z() < vertice.Z() {
				ret.SetZ(vertice.Z())
			}
		}
	}

	return ret
}

type reader struct{}

// Reader возвращает читатель STL модели.
func Reader(options *data.Options) handler.ModelReader {
	return &reader{}
}

func (r reader) Read(filename string) (data.Model, error) {
	model := &Model{}
	if _, err := os.Stat(filename); errors.Is(err, os.ErrNotExist) {
		return model, os.ErrNotExist
	}
	stl.CopyFile(filename, model)
	return model, nil
}

// stlTriangleToFace преобразует треугольник из пакета stl
// в грань.
func stlTriangleToFace(t stl.Triangle) face {
	return face{vectors: [3]data.MicroVec3{
		data.NewMicroVec3(
			data.Millimeter(t.Vertices[0][0]).ToMicrometer(),
			data.Millimeter(t.Vertices[0][1]).ToMicrometer(),
			data.Millimeter(t.Vertices[0][2]).ToMicrometer()),
		data.NewMicroVec3(
			data.Millimeter(t.Vertices[1][0]).ToMicrometer(),
			data.Millimeter(t.Vertices[1][1]).ToMicrometer(),
			data.Millimeter(t.Vertices[1][2]).ToMicrometer()),
		data.NewMicroVec3(
			data.Millimeter(t.Vertices[2][0]).ToMicrometer(),
			data.Millimeter(t.Vertices[2][1]).ToMicrometer(),
			data.Millimeter(t.Vertices[2][2]).ToMicrometer()),
	}}
}
