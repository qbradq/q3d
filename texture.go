package q3d

import (
	"image"
	"image/color"
)

// Texture is a 2D image buffer used for texturing triangles.
type Texture struct {
	*image.RGBA
}

// Sample returns the color of the texel at the given UV coordinates.
// Coordinates are clamped to the [0, 1] range.
func (t *Texture) Sample(u, v float32) color.RGBA {
	if t == nil || t.RGBA == nil {
		return color.RGBA{255, 0, 255, 255} // Return magenta for nil texture
	}
	bounds := t.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Clamp UV coordinates
	// Repeat UV coordinates
	u = u - float32(int(u))
	if u < 0 {
		u += 1
	}
	v = v - float32(int(v))
	if v < 0 {
		v += 1
	}

	// Because image coordinates start at the top-left, we need to flip the V coordinate.
	// Because image coordinates start at the top-left, we need to flip the V coordinate.
	x := int(u * float32(width))
	y := int((1 - v) * float32(height))

	// Clamp to bounds (handle edge case where u=1.0 or v=0.0 resulting in index=width/height)
	if x >= width {
		x = width - 1
	}
	if y >= height {
		y = height - 1
	}

	return t.RGBA.RGBAAt(x, y)
}
