package q3d

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestCamera_UpdateMatrices(t *testing.T) {
	cam := &Camera{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 5},
		},
		FOV:          45,
		Near:         0.1,
		Far:          100,
		RenderTarget: NewFrameBuffer(100, 100),
	}

	cam.UpdateMatrices()

	// Just check if matrices are not zero/identity (unless expected)
	// View matrix looking at origin from (0,0,5) should have translation
	if cam.viewMatrix == mgl32.Ident4() {
		t.Errorf("ViewMatrix is identity after update")
	}

	if cam.projectionMatrix == mgl32.Ident4() {
		t.Errorf("ProjectionMatrix is identity after update")
	}

	if cam.ViewMatrix() != cam.viewMatrix {
		t.Errorf("ViewMatrix getter returned different value")
	}

	if cam.ProjectionMatrix() != cam.projectionMatrix {
		t.Errorf("ProjectionMatrix getter returned different value")
	}
}
