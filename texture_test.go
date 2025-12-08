package q3d

import (
	"image"
	"image/color"
	"testing"
)

func TestTexture_Sample(t *testing.T) {
	// Create a 2x2 texture
	// (0,0) Red, (1,0) Green
	// (0,1) Blue, (1,1) White
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	img.Set(1, 0, color.RGBA{0, 255, 0, 255})
	img.Set(0, 1, color.RGBA{0, 0, 255, 255})
	img.Set(1, 1, color.RGBA{255, 255, 255, 255})

	tex := &Texture{
		RGBA: img,
	}

	// Sample (0.25, 0.25) -> Bottom-Left -> (0, 1) -> Blue
	c := tex.Sample(0.25, 0.25)
	if c.R != 0 || c.G != 0 || c.B != 255 {
		t.Errorf("Sample(0.25, 0.25) got %v, want Blue", c)
	}

	// Sample (0.75, 0.75) -> Top-Right -> (1, 0) -> Green
	c = tex.Sample(0.75, 0.75)
	if c.R != 0 || c.G != 255 || c.B != 0 {
		t.Errorf("Sample(0.75, 0.75) got %v, want Green", c)
	}

	// Test wrapping
	// 1.25 should wrap to 0.25
	c = tex.Sample(1.25, 1.25)
	if c.R != 0 || c.G != 0 || c.B != 255 {
		t.Errorf("Sample(1.25, 1.25) wrapping failed. Got %v, want Blue", c)
	}

	// -0.75 should wrap to 0.25 (since -0.75 - (-0) = -0.75. +1 = 0.25)
	c = tex.Sample(-0.75, -0.75)
	if c.R != 0 || c.G != 0 || c.B != 255 {
		t.Errorf("Sample(-0.75, -0.75) wrapping failed. Got %v, want Blue", c)
	}

	// Test wrapping/clamping? The current implementation likely just casts to int.
	// Let's check implementation behavior for out of bounds if relevant,
	// but standard behavior is usually repeat or clamp.
}
