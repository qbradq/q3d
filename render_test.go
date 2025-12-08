package q3d

import (
	"image/color"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestCamera_RenderPoints(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	cam := &Camera{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 5},
		},
		FOV:          90,
		Near:         0.1,
		Far:          100,
		RenderTarget: fb,
	}
	cam.UpdateMatrices()

	points := []Vertex{
		{Position: mgl32.Vec3{0, 0, 0}, Color: color.RGBA{255, 0, 0, 255}},
	}

	cam.RenderPoints(points, nil, 1.0)

	// Should be at center (5, 5)
	idx := (5*10 + 5) * 4
	if fb.Pix[idx] != 255 {
		t.Errorf("RenderPoints failed to draw point")
	}
}

func TestCamera_RenderLines(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	cam := &Camera{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 5},
		},
		FOV:          90,
		Near:         0.1,
		Far:          100,
		RenderTarget: fb,
	}
	cam.UpdateMatrices()

	lines := []Line{
		{
			Start: Vertex{Position: mgl32.Vec3{-1, 0, 0}, Color: color.RGBA{255, 0, 0, 255}},
			End:   Vertex{Position: mgl32.Vec3{1, 0, 0}, Color: color.RGBA{255, 0, 0, 255}},
		},
	}

	cam.RenderLines(lines, nil, color.RGBA{255, 255, 255, 255})

	// Should draw a horizontal line across center
	// (-1, 0, 0) -> (1, 0, 0) in world space
	// Camera at (0, 0, 5) looking at (0, 0, 0)
	// Projected to screen center.

	idx := (5*10 + 5) * 4
	if fb.Pix[idx] != 255 {
		t.Errorf("RenderLines failed to draw line center")
	}
}

func TestCamera_RenderMesh(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	cam := &Camera{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 5},
		},
		FOV:          90,
		Near:         0.1,
		Far:          100,
		RenderTarget: fb,
	}
	cam.UpdateMatrices()

	ctx := NewRenderContext()
	mesh := &Mesh{
		Faces: []Face{
			{
				Vertices: []Vertex{
					{Position: mgl32.Vec3{-1, -1, 0}, Color: color.RGBA{255, 0, 0, 255}},
					{Position: mgl32.Vec3{1, -1, 0}, Color: color.RGBA{0, 255, 0, 255}},
					{Position: mgl32.Vec3{0, 1, 0}, Color: color.RGBA{0, 0, 255, 255}},
				},
			},
		},
	}

	cam.RenderMesh(ctx, mesh, nil, color.RGBA{255, 255, 255, 255})

	// Should draw triangle in center
	idx := (5*10 + 5) * 4
	if fb.Pix[idx] == 0 && fb.Pix[idx+1] == 0 && fb.Pix[idx+2] == 0 {
		t.Errorf("RenderMesh failed to draw triangle")
	}
}

func TestCamera_RenderScene(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	cam := &Camera{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 5},
		},
		FOV:          90,
		Near:         0.1,
		Far:          100,
		RenderTarget: fb,
	}
	cam.UpdateMatrices()

	ctx := NewRenderContext()
	scene := NewScene()
	scene.AmbientLight = color.RGBA{255, 255, 255, 255}
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Mesh: &Mesh{
			Faces: []Face{
				{
					Vertices: []Vertex{
						{Position: mgl32.Vec3{-1, -1, 0}, Color: color.RGBA{255, 0, 0, 255}},
						{Position: mgl32.Vec3{1, -1, 0}, Color: color.RGBA{0, 255, 0, 255}},
						{Position: mgl32.Vec3{0, 1, 0}, Color: color.RGBA{0, 0, 255, 255}},
					},
				},
			},
		},
	}
	scene.AddEntity(e)

	if e.NodeIndex == -1 {
		t.Errorf("Entity not added to scene")
	}
	if len(scene.Nodes[e.NodeIndex].Entities) == 0 {
		t.Errorf("Entity not found in node")
	}

	cam.RenderScene(ctx, scene, nil)

	// Should draw triangle in center
	idx := (5*10 + 5) * 4
	if fb.Pix[idx] == 0 && fb.Pix[idx+1] == 0 && fb.Pix[idx+2] == 0 {
		t.Errorf("RenderScene failed to draw entity. NodeIndex: %d, Entities in node: %d", e.NodeIndex, len(scene.Nodes[e.NodeIndex].Entities))
	}
}
