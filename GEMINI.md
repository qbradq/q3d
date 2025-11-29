# Project Context: Q3D Software Renderer

## Overview
`q3d` is a software 3D rendering library written in Go. It implements a complete rendering pipeline from scratch, including geometry processing, clipping, and rasterization, without relying on hardware acceleration APIs like OpenGL or Vulkan. It is designed to be used as a library by other applications.

## Key Features
*   **Software Rasterization:** Implements low-level rasterization algorithms (Bresenham for lines, Barycentric coordinates for triangles).
*   **Z-Buffering:** Includes a depth buffer for hidden surface removal.
*   **Spatial Partitioning:** Uses a linear octree (`Scene`) for efficient entity management and culling.
*   **Clipping:** Implements Sutherland-Hodgman polygon clipping and frustum culling.
*   **Math:** Utilizes `github.com/go-gl/mathgl` for vector and matrix mathematics.

## Architecture & Core Components

### `q3d` Package
The library is contained within the `q3d` package.

*   **`FrameBuffer` (`framebuffer.go`):** The core render target. It manages pixel data (`Pix`) and the depth buffer (`DepthBuffer`). It provides methods for clearing the screen, setting pixels, drawing lines, and filling textured triangles with perspective-correct interpolation.
*   **`Scene` (`scene.go`):** Manages the collection of 3D objects (`Entities`). It uses a linear octree structure to optimize spatial queries and updates.
*   **`RenderContext` (`q3d.go`):** A helper structure to manage memory allocations during the rendering frame (e.g., for transformed vertices and clipped polygons).
*   **`Vertex` & `Triangle` (`q3d.go`):** fundamental geometric primitives. `Vertex` holds position, texture coordinates, normal, and color.

## Key Files
*   `q3d.go`: Defines core data types (`Vertex`, `Triangle`, `RenderContext`) and clipping logic.
*   `framebuffer.go`: Implementation of the rasterizer and framebuffer management.
*   `scene.go`: Implementation of the scene graph and linear octree.
*   `go.mod`: Module definition, specifying Go 1.25 and the `mathgl` dependency.

## Development & Usage

### Prerequisites
*   Go 1.25 or higher.

### Building
To build the library:
```bash
go build ./...
```

### Dependencies
*   `github.com/go-gl/mathgl`: Used for 3D math operations (Vectors, Matrices).

### Conventions
*   **Coordinate System:** Right-handed coordinate system (implied by `mathgl` usage and standard graphics conventions).
*   **Memory Management:** The `RenderContext` is designed to be reused across frames to minimize garbage collection pressure during the render loop.
*   **No Tests:** Currently, there are no unit tests present in the repository.
