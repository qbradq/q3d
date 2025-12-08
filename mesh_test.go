package q3d

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestMesh_AddConvexPolygon(t *testing.T) {
	m := &Mesh{}

	v0 := Vertex{Position: mgl32.Vec3{0, 0, 0}}
	v1 := Vertex{Position: mgl32.Vec3{1, 0, 0}}
	v2 := Vertex{Position: mgl32.Vec3{0, 1, 0}}

	m.AddConvexPolygon(nil, v0, v1, v2)

	if len(m.Faces) != 1 {
		t.Errorf("AddConvexPolygon failed to add face")
	}

	face := m.Faces[0]
	if len(face.Vertices) != 3 {
		t.Errorf("Face has wrong number of vertices")
	}

	// Check normal
	// (1,0,0) x (0,1,0) = (0,0,1)
	if !face.Normal.ApproxEqual(mgl32.Vec3{0, 0, 1}) {
		t.Errorf("Face normal incorrect. Got %v", face.Normal)
	}
}
