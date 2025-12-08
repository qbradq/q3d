package q3d

import (
	"image/color"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestClipLineSegment(t *testing.T) {
	tests := []struct {
		name     string
		v0, v1   mgl32.Vec4
		wantV0   mgl32.Vec4
		wantV1   mgl32.Vec4
		wantKeep bool
	}{
		{
			name:     "Inside frustum",
			v0:       mgl32.Vec4{0, 0, 0, 1},
			v1:       mgl32.Vec4{0, 0, 0.5, 1},
			wantV0:   mgl32.Vec4{0, 0, 0, 1},
			wantV1:   mgl32.Vec4{0, 0, 0.5, 1},
			wantKeep: true,
		},
		{
			name:     "Fully outside (Left)",
			v0:       mgl32.Vec4{-2, 0, 0, 1},
			v1:       mgl32.Vec4{-3, 0, 0, 1},
			wantKeep: false,
		},
		{
			name:     "Fully outside (Behind)",
			v0:       mgl32.Vec4{0, 0, -2, 1},
			v1:       mgl32.Vec4{0, 0, -3, 1},
			wantKeep: false,
		},
		{
			name:     "Crossing Left Plane",
			v0:       mgl32.Vec4{0, 0, 0, 1},  // Inside
			v1:       mgl32.Vec4{-2, 0, 0, 1}, // Outside
			wantKeep: true,
			// Intersection with x = -w (Left plane: w + x = 0)
			// v(t) = v0 + t*(v1-v0) = (0,0,0,1) + t*(-2,0,0,0) = (-2t, 0, 0, 1)
			// w(t) + x(t) = 1 + (-2t) = 0 => 1 = 2t => t = 0.5
			// Intersection = (-1, 0, 0, 1)
			wantV0: mgl32.Vec4{0, 0, 0, 1},
			wantV1: mgl32.Vec4{-1, 0, 0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotV0, gotV1, gotKeep := clipLineSegment(tt.v0, tt.v1)
			if gotKeep != tt.wantKeep {
				t.Errorf("clipLineSegment() gotKeep = %v, want %v", gotKeep, tt.wantKeep)
			}
			if !gotKeep {
				return
			}
			if !gotV0.ApproxEqual(tt.wantV0) {
				t.Errorf("clipLineSegment() gotV0 = %v, want %v", gotV0, tt.wantV0)
			}
			if !gotV1.ApproxEqual(tt.wantV1) {
				t.Errorf("clipLineSegment() gotV1 = %v, want %v", gotV1, tt.wantV1)
			}
		})
	}
}

func TestClipPolygon(t *testing.T) {
	// Define a simple square polygon
	polygon := []clippingVertex{
		{ClipPos: mgl32.Vec4{1, 1, 0, 1}, Color: color.RGBA{255, 0, 0, 255}},
		{ClipPos: mgl32.Vec4{-1, 1, 0, 1}, Color: color.RGBA{0, 255, 0, 255}},
		{ClipPos: mgl32.Vec4{-1, -1, 0, 1}, Color: color.RGBA{0, 0, 255, 255}},
		{ClipPos: mgl32.Vec4{1, -1, 0, 1}, Color: color.RGBA{255, 255, 255, 255}},
	}

	// Clip against Right plane (w - x >= 0 => 1 - x >= 0 => x <= 1)
	// Our polygon is exactly on the boundary x=1 and x=-1.
	// Let's try clipping against x=0 (w=1, so we want x <= 0).
	// Plane equation: -x >= 0 (Wait, standard planes are w+x, w-x etc.)
	// Let's use a custom plane function: -x
	distFunc := func(v mgl32.Vec4) float32 {
		return -v.X() // Keep if x <= 0
	}

	clipped := clipPolygon(polygon, distFunc)

	// Expected:
	// (1,1) -> Outside
	// (-1,1) -> Inside. Edge (1,1)->(-1,1) crosses x=0 at (0,1).
	// (-1,-1) -> Inside. Edge (-1,1)->(-1,-1) is inside.
	// (1,-1) -> Outside. Edge (-1,-1)->(1,-1) crosses x=0 at (0,-1).
	// Edge (1,-1)->(1,1) is outside.

	// Resulting vertices should be: (0,1), (-1,1), (-1,-1), (0,-1)
	if len(clipped) != 4 {
		t.Errorf("clipPolygon() returned %d vertices, want 4", len(clipped))
	}

	// Check approximate positions
	expected := []mgl32.Vec4{
		{0, 1, 0, 1},
		{-1, 1, 0, 1},
		{-1, -1, 0, 1},
		{0, -1, 0, 1},
	}

	for i, v := range clipped {
		if !v.ClipPos.ApproxEqual(expected[i]) {
			t.Errorf("clipPolygon() vertex[%d] = %v, want %v", i, v.ClipPos, expected[i])
		}
	}
}

func TestNdcToScreen(t *testing.T) {
	width, height := float32(800), float32(600)

	tests := []struct {
		ndc   mgl32.Vec3
		wantX float32
		wantY float32
	}{
		{mgl32.Vec3{0, 0, 0}, 400, 300},  // Center
		{mgl32.Vec3{-1, 1, 0}, 0, 0},     // Top-Left
		{mgl32.Vec3{1, -1, 0}, 800, 600}, // Bottom-Right
		{mgl32.Vec3{1, 1, 0}, 800, 0},    // Top-Right
		{mgl32.Vec3{-1, -1, 0}, 0, 600},  // Bottom-Left
	}

	for _, tt := range tests {
		x, y := ndcToScreen(tt.ndc, width, height)
		if x != tt.wantX || y != tt.wantY {
			t.Errorf("ndcToScreen(%v) = (%v, %v), want (%v, %v)", tt.ndc, x, y, tt.wantX, tt.wantY)
		}
	}
}

func BenchmarkClipPolygon(b *testing.B) {
	polygon := []clippingVertex{
		{ClipPos: mgl32.Vec4{1, 1, 0, 1}},
		{ClipPos: mgl32.Vec4{-1, 1, 0, 1}},
		{ClipPos: mgl32.Vec4{-1, -1, 0, 1}},
		{ClipPos: mgl32.Vec4{1, -1, 0, 1}},
	}
	distFunc := func(v mgl32.Vec4) float32 { return v.W() - v.X() } // Right plane

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = clipPolygon(polygon, distFunc)
	}
}

func BenchmarkClipPolygonNoAlloc(b *testing.B) {
	polygon := []clippingVertex{
		{ClipPos: mgl32.Vec4{1, 1, 0, 1}},
		{ClipPos: mgl32.Vec4{-1, 1, 0, 1}},
		{ClipPos: mgl32.Vec4{-1, -1, 0, 1}},
		{ClipPos: mgl32.Vec4{1, -1, 0, 1}},
	}
	output := make([]clippingVertex, 0, 8)
	distFunc := func(v mgl32.Vec4) float32 { return v.W() - v.X() } // Right plane

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		output = clipPolygonNoAlloc(output, polygon, distFunc)
	}
}

func approxEqualVec3(v1, v2 mgl32.Vec3, epsilon float32) bool {
	return v1.Sub(v2).Len() < epsilon
}

func TestHelpers(t *testing.T) {
	if abs(-5) != 5 {
		t.Errorf("abs(-5) = %d, want 5", abs(-5))
	}
	if abs(5) != 5 {
		t.Errorf("abs(5) = %d, want 5", abs(5))
	}

	if min(1, 2) != 1 {
		t.Errorf("min(1, 2) = %d, want 1", min(1, 2))
	}
	if min(2, 1) != 1 {
		t.Errorf("min(2, 1) = %d, want 1", min(2, 1))
	}

	if max(1, 2) != 2 {
		t.Errorf("max(1, 2) = %d, want 2", max(1, 2))
	}
	if max(2, 1) != 2 {
		t.Errorf("max(2, 1) = %d, want 2", max(2, 1))
	}

	// Test clampInt (internal but accessible in package)
	if clampInt(5, 0, 10) != 5 {
		t.Errorf("clampInt(5, 0, 10) = %d, want 5", clampInt(5, 0, 10))
	}
	if clampInt(-5, 0, 10) != 0 {
		t.Errorf("clampInt(-5, 0, 10) = %d, want 0", clampInt(-5, 0, 10))
	}
	if clampInt(15, 0, 10) != 10 {
		t.Errorf("clampInt(15, 0, 10) = %d, want 10", clampInt(15, 0, 10))
	}
}

func TestNewRenderContext(t *testing.T) {
	ctx := NewRenderContext()
	if ctx == nil {
		t.Errorf("NewRenderContext returned nil")
	}
	if cap(ctx.transformedVertices) == 0 {
		t.Errorf("NewRenderContext transformedVertices not pre-allocated")
	}
	if cap(ctx.triangles) == 0 {
		t.Errorf("NewRenderContext triangles not pre-allocated")
	}
}
