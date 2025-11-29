# Q3D Software Renderer

This package was written using Gemini CLI, Antigravity, and Gemini 2.5 and 3. It
is inteded to be used by language models.

Q3D is a pure Go software 3D rendering library. It implements a complete
rendering pipeline from scratch, including geometry processing, clipping, and
rasterization, without relying on hardware acceleration APIs like OpenGL or
Vulkan. It is designed to be used as a library by other applications and is
suitable for educational purposes or environments where hardware acceleration is
unavailable.

## Features

*   **Software Rasterization**: Implements low-level rasterization algorithms
    (Bresenham for lines, Barycentric coordinates for triangles).
*   **Z-Buffering**: Includes a depth buffer for hidden surface removal.
*   **Spatial Partitioning**: Uses a linear octree (`Scene`) for efficient
    entity management and culling.
*   **Clipping**: Implements Sutherland-Hodgman polygon clipping and frustum
    culling.
*   **Math**: Utilizes `github.com/go-gl/mathgl` for vector and matrix
    mathematics.

## Installation

```bash
go get github.com/qbradq/q3d
```

## Usage

### 1. Basic Framebuffer Operations

This example demonstrates how to create a framebuffer, clear it, and set
individual pixels.

```go
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/qbradq/q3d"
)

func main() {
	// Create a new 640x480 framebuffer
	width, height := 640, 480
	fb := q3d.NewFrameBuffer(width, height)

	// Clear the framebuffer to black
	fb.Clear(color.Black)

	// Set a single red pixel at (100, 100) with depth 0.5
	// Result: The pixel at (100, 100) becomes red (255, 0, 0, 255).
	fb.SetPixel(100, 100, 0.5, color.RGBA{255, 0, 0, 255})

	// Draw a green line from (10, 10) to (200, 200)
	// Result: A green line is drawn between the two points.
	fb.DrawLine(10, 10, 200, 200, 0.5, 0.5, color.RGBA{0, 255, 0, 255})

	// Save the result to a PNG file
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	fb.Copy(img)

	f, _ := os.Create("output.png")
	defer f.Close()
	png.Encode(f, img)
}
```

### 2. Rendering a Scene

This example demonstrates how to set up a scene, add an entity with a mesh, and
render it using a camera.

```go
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/qbradq/q3d"
)

func main() {
	// 1. Create a Scene
	scene := q3d.NewScene()
	scene.AmbientLight = color.RGBA{50, 50, 50, 255}

	// 2. Create a Mesh (a simple triangle)
	mesh := &q3d.Mesh{}
	v1 := q3d.Vertex{Position: mgl32.Vec3{-1, -1, 0}, Color: color.RGBA{255, 0, 0, 255}}
	v2 := q3d.Vertex{Position: mgl32.Vec3{1, -1, 0}, Color: color.RGBA{0, 255, 0, 255}}
	v3 := q3d.Vertex{Position: mgl32.Vec3{0, 1, 0}, Color: color.RGBA{0, 0, 255, 255}}
	mesh.AddConvexPolygon(nil, v1, v2, v3)

	// 3. Create an Entity with the mesh
	entity := &q3d.Entity{
		Position: mgl32.Vec3{0, 0, -5}, // Place it 5 units in front of the camera
		Rotation: mgl32.QuatIdent(),
		Mesh:     mesh,
	}
	scene.AddEntity(entity)

	// 4. Create a Camera and Framebuffer
	width, height := 640, 480
	fb := q3d.NewFrameBuffer(width, height)
	camera := &q3d.Camera{
		FOV:          60,
		Near:         0.1,
		Far:          100.0,
		RenderTarget: fb,
		Entity: q3d.Entity{
			Position: mgl32.Vec3{0, 0, 0},
			Rotation: mgl32.QuatIdent(),
		},
	}
	camera.UpdateMatrices()

	// 5. Render the Scene
	ctx := q3d.NewRenderContext()
	
	// Clear the background
	fb.Clear(color.RGBA{20, 20, 20, 255})
	
	// Render
	// Result: The framebuffer is filled with the rendered scene. 
	// A multi-colored triangle (interpolated from vertex colors) is visible in the center against a dark gray background.
	camera.RenderScene(ctx, scene, nil)

	// Save to file (omitted for brevity, same as above)
}
```

## Key Types

*   **`FrameBuffer`**: The render target. Manages pixel data and depth buffer.
*   **`Scene`**: Manages a collection of `Entity` objects using a linear octree.
*   **`Entity`**: An object in the scene with position, rotation, and an
    optional `Mesh`.
*   **`Camera`**: A special entity that defines the view and projection matrices
    for rendering.
*   **`RenderContext`**: A helper struct to manage memory allocations during the
    rendering frame.

## License

This project is licensed under the LGPL-3.0-or-later license.
