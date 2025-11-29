package q3d

import "github.com/go-gl/mathgl/mgl32"

// Face represents a single convex polygon on a mesh.
type Face struct {
	Vertices []Vertex
	Texture  *Texture
	Normal   mgl32.Vec3
}

// Mesh is a 3D mesh.
type Mesh struct {
	Faces []Face
}

// AddConvexPolygon adds a new convex polygon to the mesh as a single face.
// The face normal is calculated from the first three vertices and applied to all vertices of the face.
func (m *Mesh) AddConvexPolygon(tex *Texture, points ...Vertex) {
	if len(points) < 3 {
		return // A polygon must have at least 3 vertices.
	}

	// Calculate the face normal from the first three vertices.
	// This assumes the vertices are provided in a consistent winding order (e.g., counter-clockwise).
	v1 := points[1].Position.Sub(points[0].Position)
	v2 := points[2].Position.Sub(points[0].Position)
	normal := v1.Cross(v2).Normalize()

	// Create a new slice for the face's vertices and assign the calculated normal to each.
	faceVertices := make([]Vertex, len(points))
	for i, p := range points {
		faceVertices[i] = p
		faceVertices[i].Normal = normal // Use the same normal for all vertices for flat shading.
	}

	face := Face{
		Vertices: faceVertices,
		Texture:  tex,
		Normal:   normal,
	}
	m.Faces = append(m.Faces, face)
}
