package q3d

import (
	"image"
	"image/color"
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// FrameBuffer is a pixel buffer for rendering.
type FrameBuffer struct {
	Pix         []byte
	DepthBuffer []float32
	Width       int
	Height      int
}

// NewFrameBuffer returns a new FrameBuffer with the given dimensions, cleared to opaque black.
func NewFrameBuffer(width, height int) *FrameBuffer {
	if width <= 0 || height <= 0 {
		panic("width and height must be positive")
	}

	pix := make([]byte, width*height*4)
	// Initialize to opaque black (R=0, G=0, B=0, A=255)
	for i := 3; i < len(pix); i += 4 {
		pix[i] = 255 // Alpha channel
	}

	depthBuffer := make([]float32, width*height)
	for i := range depthBuffer {
		depthBuffer[i] = float32(math.MaxFloat32)
	}

	return &FrameBuffer{
		Pix:         pix,
		DepthBuffer: depthBuffer,
		Width:       width,
		Height:      height,
	}
}

// Copy copies the current contents of the buffer to the image.
func (fb *FrameBuffer) Copy(dest *image.RGBA) {
	if len(fb.Pix) != len(dest.Pix) {
		// This indicates a mismatch in buffer sizes.
		panic("FrameBuffer size mismatch with destination image.RGBA Pix buffer")
	}
	copy(dest.Pix, fb.Pix)
}

// Clear clears the entire buffer to the specified color.
func (fb *FrameBuffer) Clear(c color.Color) {
	r, g, b, a := c.RGBA()

	// The RGBA() method returns uint32, where the color components are 16-bit
	// values (0x0000-0xffff). Our Pix buffer uses 8-bit values (0x00-0xff).
	// We need to shift right by 8 bits to convert.
	r8 := byte(r >> 8)
	g8 := byte(g >> 8)
	b8 := byte(b >> 8)
	a8 := byte(a >> 8)

	for i := 0; i < len(fb.Pix); i += 4 {
		fb.Pix[i] = r8
		fb.Pix[i+1] = g8
		fb.Pix[i+2] = b8
		fb.Pix[i+3] = a8
	}

	for i := range fb.DepthBuffer {
		fb.DepthBuffer[i] = float32(math.MaxFloat32)
	}
}

// SetPixel sets the color of a pixel at the given coordinates.
func (fb *FrameBuffer) SetPixel(x, y int, z float32, c color.RGBA) {
	if x < 0 || x >= fb.Width || y < 0 || y >= fb.Height {
		return // Out of bounds
	}
	index := y*fb.Width + x
	if z < fb.DepthBuffer[index] {
		fb.DepthBuffer[index] = z
		pixIndex := index * 4
		fb.Pix[pixIndex] = c.R
		fb.Pix[pixIndex+1] = c.G
		fb.Pix[pixIndex+2] = c.B
		fb.Pix[pixIndex+3] = c.A
	}
}

// DrawLine draws a line on the framebuffer using Bresenham's algorithm.
func (fb *FrameBuffer) DrawLine(x0, y0, x1, y1 int, z0, z1 float32, c color.RGBA) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy

	z := z0
	var dz float32
	if dx > -dy { // More horizontal
		if dx != 0 {
			dz = (z1 - z0) / float32(dx)
		}
	} else { // More vertical
		if dy != 0 {
			dz = (z1 - z0) / float32(-dy)
		}
	}

	for {
		fb.SetPixel(x0, y0, z, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
			if dx > -dy { // Step z on major axis
				z += dz
			}
		}
		if e2 <= dx {
			err += dx
			y0 += sy
			if -dy >= dx { // Step z on major axis
				z += dz
			}
		}
	}
}

// FillTriangle fills a triangle on the framebuffer using barycentric coordinates and interpolates vertex attributes.
// v0, v1, v2 are screen-space rasterVertex objects containing screen-space coordinates, 1/W, and color.
func (fb *FrameBuffer) FillTriangle(v0, v1, v2 rasterVertex, texture *Texture, lights []Light, ambientLight color.RGBA) {
	// Use float coordinates for higher precision to avoid seams
	fx0, fy0 := v0.ScreenPos.X(), v0.ScreenPos.Y()
	fx1, fy1 := v1.ScreenPos.X(), v1.ScreenPos.Y()
	fx2, fy2 := v2.ScreenPos.X(), v2.ScreenPos.Y()

	// Bounding box for the triangle (still integers for iteration)
	minX := int(minFloat(fx0, minFloat(fx1, fx2)))
	minY := int(minFloat(fy0, minFloat(fy1, fy2)))
	maxX := int(maxFloat(fx0, maxFloat(fx1, fx2))) + 1 // +1 to ensure coverage
	maxY := int(maxFloat(fy0, maxFloat(fy1, fy2))) + 1

	// Clip to screen bounds
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= fb.Width {
		maxX = fb.Width - 1
	}
	if maxY >= fb.Height {
		maxY = fb.Height - 1
	}

	// Precompute common values for barycentric coordinates denominator
	// (x1-x0)*(y2-y0) - (y1-y0)*(x2-x0) is twice the signed area of triangle v0v1v2
	denom := (fx1-fx0)*(fy2-fy0) - (fy1-fy0)*(fx2-fx0)
	if denom == 0 {
		return // Degenerate triangle
	}

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			// Sample at pixel center
			px, py := float32(x)+0.5, float32(y)+0.5

			// Calculate barycentric coordinates (alpha, beta, gamma)
			alpha := ((fx1-px)*(fy2-py) - (fy1-py)*(fx2-px)) / denom
			beta := ((fx2-px)*(fy0-py) - (fy2-py)*(fx0-px)) / denom
			gamma := 1.0 - alpha - beta // Since alpha + beta + gamma = 1

			if alpha >= 0 && beta >= 0 && gamma >= 0 {
				// Interpolate 1/W for perspective correction
				oneOverW := alpha*v0.OneOverW + beta*v1.OneOverW + gamma*v2.OneOverW
				w := 1.0 / oneOverW

				// Interpolate depth (perspective-correct)
				// The depth value is already in NDC space [-1, 1], so we can interpolate it
				// just like other attributes.
				depth := (alpha*v0.Depth*v0.OneOverW + beta*v1.Depth*v1.OneOverW + gamma*v2.Depth*v2.OneOverW) * w

				// Interpolate color components (perspective-correct)
				r := (alpha*float32(v0.Color.R)*v0.OneOverW + beta*float32(v1.Color.R)*v1.OneOverW + gamma*float32(v2.Color.R)*v2.OneOverW) * w
				g := (alpha*float32(v0.Color.G)*v0.OneOverW + beta*float32(v1.Color.G)*v1.OneOverW + gamma*float32(v2.Color.G)*v2.OneOverW) * w
				b := (alpha*float32(v0.Color.B)*v0.OneOverW + beta*float32(v1.Color.B)*v1.OneOverW + gamma*float32(v2.Color.B)*v2.OneOverW) * w
				a := (alpha*float32(v0.Color.A)*v0.OneOverW + beta*float32(v1.Color.A)*v1.OneOverW + gamma*float32(v2.Color.A)*v2.OneOverW) * w

				// Base color from vertex colors
				finalColor := color.RGBA{byte(r), byte(g), byte(b), byte(a)}

				// Interpolate texture coordinates (perspective-correct)
				u := (alpha*v0.TexCoord.X()*v0.OneOverW + beta*v1.TexCoord.X()*v1.OneOverW + gamma*v2.TexCoord.X()*v2.OneOverW) * w
				v := (alpha*v0.TexCoord.Y()*v0.OneOverW + beta*v1.TexCoord.Y()*v1.OneOverW + gamma*v2.TexCoord.Y()*v2.OneOverW) * w

				if texture != nil {
					// Sample texture
					texColor := texture.Sample(u, v)

					// Modulate texture color with vertex color
					finalColor.R = byte(float32(finalColor.R) / 255 * float32(texColor.R))
					finalColor.G = byte(float32(finalColor.G) / 255 * float32(texColor.G))
					finalColor.B = byte(float32(finalColor.B) / 255 * float32(texColor.B))
					finalColor.A = byte(float32(finalColor.A) / 255 * float32(texColor.A))
				}

				// Interpolate Normal and WorldPos (perspective-correct)
				nx := (alpha*v0.Normal.X()*v0.OneOverW + beta*v1.Normal.X()*v1.OneOverW + gamma*v2.Normal.X()*v2.OneOverW) * w
				ny := (alpha*v0.Normal.Y()*v0.OneOverW + beta*v1.Normal.Y()*v1.OneOverW + gamma*v2.Normal.Y()*v2.OneOverW) * w
				nz := (alpha*v0.Normal.Z()*v0.OneOverW + beta*v1.Normal.Z()*v1.OneOverW + gamma*v2.Normal.Z()*v2.OneOverW) * w
				normal := mgl32.Vec3{nx, ny, nz}

				wx := (alpha*v0.WorldPos.X()*v0.OneOverW + beta*v1.WorldPos.X()*v1.OneOverW + gamma*v2.WorldPos.X()*v2.OneOverW) * w
				wy := (alpha*v0.WorldPos.Y()*v0.OneOverW + beta*v1.WorldPos.Y()*v1.OneOverW + gamma*v2.WorldPos.Y()*v2.OneOverW) * w
				wz := (alpha*v0.WorldPos.Z()*v0.OneOverW + beta*v1.WorldPos.Z()*v1.OneOverW + gamma*v2.WorldPos.Z()*v2.OneOverW) * w
				worldPos := mgl32.Vec3{wx, wy, wz}

				// Calculate Lighting
				finalColor = CalculateLighting(worldPos, normal, finalColor, lights, ambientLight)

				fb.SetPixel(x, y, depth, finalColor)
			}
		}
	}
}

func minFloat(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
