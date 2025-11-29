package q3d

import (
	"image/color"

	"github.com/go-gl/mathgl/mgl32"
)

// Camera is a 3D camera.
type Camera struct {
	Entity
	FOV          float32
	Near         float32
	Far          float32
	RenderTarget *FrameBuffer

	viewMatrix       mgl32.Mat4
	projectionMatrix mgl32.Mat4
}

// UpdateViewMatrix calculates the view matrix from the camera's position and rotation.
func (c *Camera) UpdateViewMatrix() {
	// The camera's position is c.Position from the embedded Entity.
	// The "target" of the camera is a point in front of it.
	// We start with a forward vector and rotate it by the camera's rotation.
	forward := c.Rotation.Rotate(mgl32.Vec3{0, 0, -1})
	target := c.Position.Add(forward)

	// The "up" vector, also rotated by the camera's rotation.
	up := c.Rotation.Rotate(mgl32.Vec3{0, 1, 0})

	c.viewMatrix = mgl32.LookAtV(c.Position, target, up)
}

// UpdateProjectionMatrix calculates the projection matrix.
func (c *Camera) UpdateProjectionMatrix() {
	if c.RenderTarget == nil || c.RenderTarget.Width == 0 || c.RenderTarget.Height == 0 {
		// Cannot compute projection matrix without a valid render target.
		// Set to identity.
		c.projectionMatrix = mgl32.Ident4()
		return
	}
	aspectRatio := float32(c.RenderTarget.Width) / float32(c.RenderTarget.Height)
	fovRad := mgl32.DegToRad(c.FOV)
	c.projectionMatrix = mgl32.Perspective(fovRad, aspectRatio, c.Near, c.Far)
}

// UpdateMatrices updates all cached matrices.
func (c *Camera) UpdateMatrices() {
	c.UpdateViewMatrix()
	c.UpdateProjectionMatrix()
}

// ViewMatrix returns the cached view matrix.
func (c *Camera) ViewMatrix() mgl32.Mat4 {
	return c.viewMatrix
}

// ProjectionMatrix returns the cached projection matrix.
func (c *Camera) ProjectionMatrix() mgl32.Mat4 {
	return c.projectionMatrix
}

// RenderPoints renders points to the render target.
func (c *Camera) RenderPoints(points []Vertex, lights []Light, ambientLightLevel float32) {
	vpMatrix := c.projectionMatrix.Mul4(c.viewMatrix)

	fb := c.RenderTarget
	width := float32(fb.Width)
	height := float32(fb.Height)

	for _, v := range points {
		// Transform to clip space
		clipPos := vpMatrix.Mul4x1(v.Position.Vec4(1))

		// Clip
		if clipPos.X() < -clipPos.W() || clipPos.X() > clipPos.W() ||
			clipPos.Y() < -clipPos.W() || clipPos.Y() > clipPos.W() ||
			clipPos.Z() < -clipPos.W() || clipPos.Z() > clipPos.W() {
			continue
		}

		// Perspective divide to get NDC
		ndcPos := clipPos.Vec3().Mul(1.0 / clipPos.W())

		// Viewport transform to screen space
		screenX := (ndcPos.X() + 1) * 0.5 * width
		screenY := (1 - ndcPos.Y()) * 0.5 * height

		// TODO: Lighting
		finalColor := v.Color

		// Draw the pixel
		fb.SetPixel(int(screenX), int(screenY), ndcPos.Z(), finalColor)
	}
}

// RenderLines renders lines to the render target, clipping them against the view frustum.
func (c *Camera) RenderLines(lines []Line, lights []Light, ambientLight color.RGBA) {
	vpMatrix := c.projectionMatrix.Mul4(c.viewMatrix)
	fb := c.RenderTarget
	width := float32(fb.Width)
	height := float32(fb.Height)

	for _, line := range lines {
		v0 := vpMatrix.Mul4x1(line.Start.Position.Vec4(1))
		v1 := vpMatrix.Mul4x1(line.End.Position.Vec4(1))

		clippedV0, clippedV1, visible := clipLineSegment(v0, v1)

		if !visible {
			continue
		}

		// TODO: Lighting on line.Start.Color and line.End.Color

		startNDC := clippedV0.Vec3().Mul(1.0 / clippedV0.W())
		endNDC := clippedV1.Vec3().Mul(1.0 / clippedV1.W())

		startX, startY := ndcToScreen(startNDC, width, height)
		endX, endY := ndcToScreen(endNDC, width, height)

		// For now, just use the start vertex color for the whole line.
		fb.DrawLine(int(startX), int(startY), int(endX), int(endY), startNDC.Z(), endNDC.Z(), line.Start.Color)
	}
}

// RenderTriangles renders triangles to the render target, clipping them against the view frustum.
func (c *Camera) RenderTriangles(ctx *RenderContext, triangles []Triangle, lights []Light, ambientLight color.RGBA) {
	vpMatrix := c.projectionMatrix.Mul4(c.viewMatrix)
	fb := c.RenderTarget
	width := float32(fb.Width)
	height := float32(fb.Height)

	// Define clipping planes
	distFuncs := []func(mgl32.Vec4) float32{
		func(v mgl32.Vec4) float32 { return v.W() + v.X() }, // Left
		func(v mgl32.Vec4) float32 { return v.W() - v.X() }, // Right
		func(v mgl32.Vec4) float32 { return v.W() + v.Y() }, // Bottom
		func(v mgl32.Vec4) float32 { return v.W() - v.Y() }, // Top
		func(v mgl32.Vec4) float32 { return v.W() + v.Z() }, // Near
		func(v mgl32.Vec4) float32 { return v.W() - v.Z() }, // Far
	}

	for _, tri := range triangles {
		// 1. Transform to clip space
		v1Clip := vpMatrix.Mul4x1(tri.V1.Position.Vec4(1))
		v2Clip := vpMatrix.Mul4x1(tri.V2.Position.Vec4(1))
		v3Clip := vpMatrix.Mul4x1(tri.V3.Position.Vec4(1))

		// 2. Clip the triangle against the 6 frustum planes
		poly := ctx.clippingPolygon1[:0]
		poly = append(poly,
			clippingVertex{ClipPos: v1Clip, Color: tri.V1.Color, TexCoord: tri.V1.TexCoord, Normal: tri.V1.Normal, WorldPos: tri.V1.Position},
			clippingVertex{ClipPos: v2Clip, Color: tri.V2.Color, TexCoord: tri.V2.TexCoord, Normal: tri.V2.Normal, WorldPos: tri.V2.Position},
			clippingVertex{ClipPos: v3Clip, Color: tri.V3.Color, TexCoord: tri.V3.TexCoord, Normal: tri.V3.Normal, WorldPos: tri.V3.Position},
		)

		for i, distFunc := range distFuncs {
			var outPoly []clippingVertex
			if i%2 == 0 {
				outPoly = ctx.clippingPolygon2[:0]
			} else {
				outPoly = ctx.clippingPolygon1[:0]
			}
			poly = clipPolygonNoAlloc(outPoly, poly, distFunc)
		}

		if len(poly) < 3 {
			continue
		}

		// 3. Triangulate the resulting polygon (as a triangle fan) and render
		for i := 1; i < len(poly)-1; i++ {
			clippedTri := [3]clippingVertex{poly[0], poly[i], poly[i+1]}

			// Construct rasterVertex objects for perspective-correct interpolation
			ndc0 := clippedTri[0].ClipPos.Vec3().Mul(1.0 / clippedTri[0].ClipPos.W())
			ndc1 := clippedTri[1].ClipPos.Vec3().Mul(1.0 / clippedTri[1].ClipPos.W())
			ndc2 := clippedTri[2].ClipPos.Vec3().Mul(1.0 / clippedTri[2].ClipPos.W())

			sX0, sY0 := ndcToScreen(ndc0, width, height)
			sX1, sY1 := ndcToScreen(ndc1, width, height)
			sX2, sY2 := ndcToScreen(ndc2, width, height)

			// Back-face culling in screen space
			// Since screen Y is inverted (increases downwards), a CCW triangle in NDC becomes CW in screen space.
			// Standard cross product area: (x1-x0)*(y2-y0) - (y1-y0)*(x2-x0)
			// For CW triangles, this area is negative.
			// We want to keep front-facing triangles, which are CCW in 3D/NDC, so CW in screen space.
			// Thus, we cull if area >= 0.
			area := (sX1-sX0)*(sY2-sY0) - (sY1-sY0)*(sX2-sX0)
			if area >= 0 {
				continue
			}

			rv0 := rasterVertex{
				ScreenPos: mgl32.Vec2{sX0, sY0},
				OneOverW:  1.0 / clippedTri[0].ClipPos.W(),
				Depth:     ndc0.Z(),
				Color:     clippedTri[0].Color,
				TexCoord:  clippedTri[0].TexCoord,
				Normal:    clippedTri[0].Normal,
				WorldPos:  clippedTri[0].WorldPos,
			}
			rv1 := rasterVertex{
				ScreenPos: mgl32.Vec2{sX1, sY1},
				OneOverW:  1.0 / clippedTri[1].ClipPos.W(),
				Depth:     ndc1.Z(),
				Color:     clippedTri[1].Color,
				TexCoord:  clippedTri[1].TexCoord,
				Normal:    clippedTri[1].Normal,
				WorldPos:  clippedTri[1].WorldPos,
			}
			rv2 := rasterVertex{
				ScreenPos: mgl32.Vec2{sX2, sY2},
				OneOverW:  1.0 / clippedTri[2].ClipPos.W(),
				Depth:     ndc2.Z(),
				Color:     clippedTri[2].Color,
				TexCoord:  clippedTri[2].TexCoord,
				Normal:    clippedTri[2].Normal,
				WorldPos:  clippedTri[2].WorldPos,
			}

			fb.FillTriangle(rv0, rv1, rv2, tri.Texture, lights, ambientLight)
		}
	}
}

// RenderMesh renders a mesh to the render target.
func (c *Camera) RenderMesh(ctx *RenderContext, mesh *Mesh, lights []Light, ambientLight color.RGBA) {
	ctx.triangles = ctx.triangles[:0]
	for _, face := range mesh.Faces {
		if len(face.Vertices) < 3 {
			continue
		}
		// Triangulate the face (as a triangle fan)
		for i := 1; i < len(face.Vertices)-1; i++ {
			tri := Triangle{
				V1:      face.Vertices[0],
				V2:      face.Vertices[i],
				V3:      face.Vertices[i+1],
				Texture: face.Texture,
			}
			ctx.triangles = append(ctx.triangles, tri)
		}
	}
	c.RenderTriangles(ctx, ctx.triangles, lights, ambientLight)
}

// RenderScene renders the scene to the render target.
func (c *Camera) RenderScene(ctx *RenderContext, scene *Scene, lights []Light) {
	// Calculate Frustum AABB for culling
	// For now, we'll just iterate all nodes and check if they are visible.
	// Since we have a linear octree, we can iterate the nodes array.
	// A better approach would be to traverse the octree structure if we had one,
	// but with the linear array we can just iterate non-empty nodes.
	// Or, we can calculate the frustum bounds and only check nodes within that range.

	// For simplicity in this step, let's iterate all nodes.
	// Optimization: Skip nodes with no entities.

	for i := range scene.Nodes {
		node := &scene.Nodes[i]
		if len(node.Entities) == 0 {
			continue
		}

		// TODO: Check if node AABB is in frustum.
		// We don't have Node AABB stored explicitly in the linear array,
		// but we could calculate it from index if needed.
		// For now, just render all entities in the node.

		for _, entity := range node.Entities {
			// Frustum culling per entity could go here
			c.RenderEntity(ctx, entity, lights, scene.AmbientLight)
		}
	}
}

// RenderEntity renders a single entity's mesh to the render target.
func (c *Camera) RenderEntity(ctx *RenderContext, entity *Entity, lights []Light, ambientLight color.RGBA) {
	if entity.Mesh == nil {
		return
	}

	// 1. Construct Model Matrix
	translationMatrix := mgl32.Translate3D(entity.Position.X(), entity.Position.Y(), entity.Position.Z())
	rotationMatrix := entity.Rotation.Mat4()
	modelMatrix := translationMatrix.Mul4(rotationMatrix)

	// 2. Transform Mesh Vertices and create triangles
	ctx.triangles = ctx.triangles[:0]
	for _, face := range entity.Mesh.Faces {
		if len(face.Vertices) < 3 {
			continue
		}

		ctx.transformedVertices = ctx.transformedVertices[:0]
		for _, v := range face.Vertices {
			// Transform position
			transformedPos := modelMatrix.Mul4x1(v.Position.Vec4(1)).Vec3()

			// Transform normal (rotate only, no translation component for normals)
			transformedNormal := entity.Rotation.Rotate(v.Normal)

			ctx.transformedVertices = append(ctx.transformedVertices, Vertex{
				Position: transformedPos,
				Color:    v.Color,
				TexCoord: v.TexCoord,
				Normal:   transformedNormal,
			})
		}

		// Triangulate the face
		for i := 1; i < len(ctx.transformedVertices)-1; i++ {
			tri := Triangle{
				V1:      ctx.transformedVertices[0],
				V2:      ctx.transformedVertices[i],
				V3:      ctx.transformedVertices[i+1],
				Texture: face.Texture,
			}
			ctx.triangles = append(ctx.triangles, tri)
		}
	}

	// 3. Call RenderTriangles with transformed triangles
	c.RenderTriangles(ctx, ctx.triangles, lights, ambientLight)
}
