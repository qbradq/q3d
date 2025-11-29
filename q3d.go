package q3d

import (
	"image/color"

	"github.com/go-gl/mathgl/mgl32"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Vertex includes all data needed for mesh rendering.
type Vertex struct {
	Position mgl32.Vec3
	TexCoord mgl32.Vec2
	Normal   mgl32.Vec3
	Color    color.RGBA
}

// rasterVertex is a helper struct used internally during rasterization
// to carry screen-space coordinates, 1/W for perspective correction, and other vertex attributes.
type rasterVertex struct {
	ScreenPos mgl32.Vec2
	OneOverW  float32
	Depth     float32
	Color     color.RGBA
	TexCoord  mgl32.Vec2
	Normal    mgl32.Vec3
	WorldPos  mgl32.Vec3
}

// clippingVertex is a helper struct used internally during clipping
// to carry clip-space coordinates and other vertex attributes.
type clippingVertex struct {
	ClipPos  mgl32.Vec4
	Color    color.RGBA
	TexCoord mgl32.Vec2
	Normal   mgl32.Vec3
	WorldPos mgl32.Vec3
}

// Line is a basic fixed-width line rendering primitive.
type Line struct {
	Start Vertex
	End   Vertex
}

// Triangle is a 3D triangle, including all data needed for mesh rendering including texture.
type Triangle struct {
	V1      Vertex
	V2      Vertex
	V3      Vertex
	Texture *Texture
}

// TriangleFan is a 3D triangle fan forming a convex polygon, including all data needed for mesh rendering including texture.
type TriangleFan struct {
	Vertices []Vertex
	Texture  *Texture
}

// RenderContext provides a reusable workspace for rendering operations to avoid heap allocations.
type RenderContext struct {
	transformedVertices []Vertex
	triangles           []Triangle
	clippingPolygon1    []clippingVertex
	clippingPolygon2    []clippingVertex
}

// NewRenderContext creates a new RenderContext with pre-allocated slices.
func NewRenderContext() *RenderContext {
	return &RenderContext{
		transformedVertices: make([]Vertex, 0, 1024),
		triangles:           make([]Triangle, 0, 1024),
		clippingPolygon1:    make([]clippingVertex, 0, 16),
		clippingPolygon2:    make([]clippingVertex, 0, 16),
	}
}

// clipLineSegment clips a line segment against all 6 frustum planes.
func clipLineSegment(v0, v1 mgl32.Vec4) (mgl32.Vec4, mgl32.Vec4, bool) {
	distFuncs := []func(mgl32.Vec4) float32{
		func(v mgl32.Vec4) float32 { return v.W() + v.X() }, // Left
		func(v mgl32.Vec4) float32 { return v.W() - v.X() }, // Right
		func(v mgl32.Vec4) float32 { return v.W() + v.Y() }, // Bottom
		func(v mgl32.Vec4) float32 { return v.W() - v.Y() }, // Top
		func(v mgl32.Vec4) float32 { return v.W() + v.Z() }, // Near
		func(v mgl32.Vec4) float32 { return v.W() - v.Z() }, // Far
	}

	currentV0, currentV1 := v0, v1

	for _, distFunc := range distFuncs {
		d0 := distFunc(currentV0)
		d1 := distFunc(currentV1)

		if d0 < 0 && d1 < 0 {
			return mgl32.Vec4{}, mgl32.Vec4{}, false // Fully outside
		}

		if d0 < 0 { // v0 is outside, v1 is inside
			t := d0 / (d0 - d1)
			currentV0 = currentV0.Add(currentV1.Sub(currentV0).Mul(t))
		} else if d1 < 0 { // v1 is outside, v0 is inside
			t := d0 / (d0 - d1)
			currentV1 = currentV0.Add(currentV1.Sub(currentV0).Mul(t))
		}
	}
	return currentV0, currentV1, true
}

// clipPolygon clips a polygon against a single plane using Sutherland-Hodgman algorithm.
// The plane is defined by the 'distFunc', which returns the signed distance to the plane.
// It also performs perspective-correct interpolation of vertex attributes.
// clipPolygon clips a polygon against a single plane using Sutherland-Hodgman algorithm.
// The plane is defined by the 'distFunc', which returns the signed distance to the plane.
// It also performs perspective-correct interpolation of vertex attributes.
func clipPolygon(polygon []clippingVertex, distFunc func(mgl32.Vec4) float32) []clippingVertex {
	if len(polygon) == 0 {
		return polygon
	}

	clipped := make([]clippingVertex, 0, len(polygon)*2)

	prevVertex := polygon[len(polygon)-1]
	prevDist := distFunc(prevVertex.ClipPos)
	prevInside := prevDist >= 0

	for _, currentVertex := range polygon {
		currentDist := distFunc(currentVertex.ClipPos)
		currentInside := currentDist >= 0

		if currentInside != prevInside {
			// The edge crosses the plane, find intersection
			t := prevDist / (prevDist - currentDist)
			intersectionClipPos := prevVertex.ClipPos.Add(currentVertex.ClipPos.Sub(prevVertex.ClipPos).Mul(t))

			// Interpolate attributes
			// We are in clip space, so we can linearly interpolate the attributes.
			// Perspective correction will be handled later by interpolating 1/w.
			newColorR := float32(prevVertex.Color.R) + t*(float32(currentVertex.Color.R)-float32(prevVertex.Color.R))
			newColorG := float32(prevVertex.Color.G) + t*(float32(currentVertex.Color.G)-float32(prevVertex.Color.G))
			newColorB := float32(prevVertex.Color.B) + t*(float32(currentVertex.Color.B)-float32(prevVertex.Color.B))
			newColorA := float32(prevVertex.Color.A) + t*(float32(currentVertex.Color.A)-float32(prevVertex.Color.A))

			intersection := clippingVertex{
				ClipPos:  intersectionClipPos,
				TexCoord: prevVertex.TexCoord.Add(currentVertex.TexCoord.Sub(prevVertex.TexCoord).Mul(t)),
				Normal:   prevVertex.Normal.Add(currentVertex.Normal.Sub(prevVertex.Normal).Mul(t)),
				WorldPos: prevVertex.WorldPos.Add(currentVertex.WorldPos.Sub(prevVertex.WorldPos).Mul(t)),
				Color: color.RGBA{
					R: uint8(newColorR),
					G: uint8(newColorG),
					B: uint8(newColorB),
					A: uint8(newColorA),
				},
			}
			clipped = append(clipped, intersection)
		}

		if currentInside {
			clipped = append(clipped, currentVertex)
		}

		prevVertex = currentVertex
		prevDist = currentDist
		prevInside = currentInside
	}
	return clipped
}

// clipPolygonNoAlloc clips a polygon against a single plane using Sutherland-Hodgman algorithm.
// The plane is defined by the 'distFunc', which returns the signed distance to the plane.
// It also performs perspective-correct interpolation of vertex attributes.
// The result is stored in the 'output' slice, which is returned.
func clipPolygonNoAlloc(output, polygon []clippingVertex, distFunc func(mgl32.Vec4) float32) []clippingVertex {
	if len(polygon) == 0 {
		return output[:0]
	}

	output = output[:0]

	prevVertex := polygon[len(polygon)-1]
	prevDist := distFunc(prevVertex.ClipPos)
	prevInside := prevDist >= 0

	for _, currentVertex := range polygon {
		currentDist := distFunc(currentVertex.ClipPos)
		currentInside := currentDist >= 0

		if currentInside != prevInside {
			// The edge crosses the plane, find intersection
			t := prevDist / (prevDist - currentDist)
			intersectionClipPos := prevVertex.ClipPos.Add(currentVertex.ClipPos.Sub(prevVertex.ClipPos).Mul(t))

			// Interpolate attributes
			// We are in clip space, so we can linearly interpolate the attributes.
			// Perspective correction will be handled later by interpolating 1/w.
			newColorR := float32(prevVertex.Color.R) + t*(float32(currentVertex.Color.R)-float32(prevVertex.Color.R))
			newColorG := float32(prevVertex.Color.G) + t*(float32(currentVertex.Color.G)-float32(prevVertex.Color.G))
			newColorB := float32(prevVertex.Color.B) + t*(float32(currentVertex.Color.B)-float32(prevVertex.Color.B))
			newColorA := float32(prevVertex.Color.A) + t*(float32(currentVertex.Color.A)-float32(prevVertex.Color.A))

			intersection := clippingVertex{
				ClipPos:  intersectionClipPos,
				TexCoord: prevVertex.TexCoord.Add(currentVertex.TexCoord.Sub(prevVertex.TexCoord).Mul(t)),
				Normal:   prevVertex.Normal.Add(currentVertex.Normal.Sub(prevVertex.Normal).Mul(t)),
				WorldPos: prevVertex.WorldPos.Add(currentVertex.WorldPos.Sub(prevVertex.WorldPos).Mul(t)),
				Color: color.RGBA{
					R: uint8(newColorR),
					G: uint8(newColorG),
					B: uint8(newColorB),
					A: uint8(newColorA),
				},
			}
			output = append(output, intersection)
		}

		if currentInside {
			output = append(output, currentVertex)
		}

		prevVertex = currentVertex
		prevDist = currentDist
		prevInside = currentInside
	}
	return output
}

func ndcToScreen(ndc mgl32.Vec3, width, height float32) (float32, float32) {
	x := (ndc.X() + 1) * 0.5 * width
	y := (1 - ndc.Y()) * 0.5 * height
	return x, y
}
