package q3d

import (
	"image"
	"image/color"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestNewFrameBuffer(t *testing.T) {
	width, height := 100, 100
	fb := NewFrameBuffer(width, height)

	if fb.Width != width {
		t.Errorf("NewFrameBuffer width = %d, want %d", fb.Width, width)
	}
	if fb.Height != height {
		t.Errorf("NewFrameBuffer height = %d, want %d", fb.Height, height)
	}
	if len(fb.Pix) != width*height*4 {
		t.Errorf("NewFrameBuffer Pix length = %d, want %d", len(fb.Pix), width*height*4)
	}
	if len(fb.DepthBuffer) != width*height {
		t.Errorf("NewFrameBuffer DepthBuffer length = %d, want %d", len(fb.DepthBuffer), width*height)
	}
}

func TestFrameBuffer_Clear(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	clearColor := color.RGBA{255, 0, 0, 255}
	fb.Clear(clearColor)

	// Check a few pixels
	for i := 0; i < len(fb.Pix); i += 4 {
		if fb.Pix[i] != clearColor.R || fb.Pix[i+1] != clearColor.G || fb.Pix[i+2] != clearColor.B || fb.Pix[i+3] != clearColor.A {
			t.Errorf("Pixel at index %d = (%d, %d, %d, %d), want (%d, %d, %d, %d)",
				i, fb.Pix[i], fb.Pix[i+1], fb.Pix[i+2], fb.Pix[i+3],
				clearColor.R, clearColor.G, clearColor.B, clearColor.A)
			break
		}
	}
}

func TestFrameBuffer_SetPixel(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	c := color.RGBA{0, 255, 0, 255}

	// Test valid pixel
	fb.SetPixel(5, 5, 0.5, c)
	idx := (5*10 + 5) * 4
	if fb.Pix[idx] != c.R || fb.Pix[idx+1] != c.G || fb.Pix[idx+2] != c.B || fb.Pix[idx+3] != c.A {
		t.Errorf("SetPixel failed to set color")
	}
	if fb.DepthBuffer[5*10+5] != 0.5 {
		t.Errorf("SetPixel failed to set depth")
	}

	// Test depth test
	c2 := color.RGBA{0, 0, 255, 255}
	fb.SetPixel(5, 5, 0.6, c2) // Should fail (0.6 > 0.5)
	if fb.Pix[idx] != c.R {
		t.Errorf("SetPixel overwrote pixel despite failing depth test")
	}

	fb.SetPixel(5, 5, 0.4, c2) // Should pass (0.4 < 0.5)
	if fb.Pix[idx] != c2.R {
		t.Errorf("SetPixel failed to overwrite pixel passing depth test")
	}
}

func TestFrameBuffer_DrawLine(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	c := color.RGBA{255, 255, 255, 255}

	// Horizontal line
	fb.DrawLine(0, 0, 5, 0, 0.5, 0.5, c)
	for x := 0; x <= 5; x++ {
		idx := (0*10 + x) * 4
		if fb.Pix[idx] != c.R {
			t.Errorf("DrawLine failed at (%d, 0)", x)
		}
	}

	// Vertical line
	fb.Clear(color.RGBA{0, 0, 0, 255})
	fb.DrawLine(0, 0, 0, 5, 0.5, 0.5, c)
	for y := 0; y <= 5; y++ {
		idx := (y*10 + 0) * 4
		if fb.Pix[idx] != c.R {
			t.Errorf("DrawLine failed at (0, %d)", y)
		}
	}
}

func TestFrameBuffer_Copy(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	fb.SetPixel(0, 0, 0, color.RGBA{255, 0, 0, 255})

	dest := image.NewRGBA(image.Rect(0, 0, 10, 10))
	fb.Copy(dest)

	if dest.Pix[0] != 255 || dest.Pix[1] != 0 || dest.Pix[2] != 0 || dest.Pix[3] != 255 {
		t.Errorf("Copy failed to copy pixel data")
	}
}

func TestFrameBuffer_FillTriangle(t *testing.T) {
	fb := NewFrameBuffer(10, 10)
	c := color.RGBA{255, 255, 255, 255}

	v0 := rasterVertex{ScreenPos: mgl32.Vec2{0, 0}, OneOverW: 1, Depth: 0.5, Color: c}
	v1 := rasterVertex{ScreenPos: mgl32.Vec2{10, 0}, OneOverW: 1, Depth: 0.5, Color: c}
	v2 := rasterVertex{ScreenPos: mgl32.Vec2{0, 10}, OneOverW: 1, Depth: 0.5, Color: c}

	fb.FillTriangle(v0, v1, v2, nil, nil, color.RGBA{255, 255, 255, 255})

	// Check a point inside (2, 2)
	idx := (2*10 + 2) * 4
	if fb.Pix[idx] != c.R {
		t.Errorf("FillTriangle failed to fill inside point (2, 2)")
	}

	// Check a point outside (8, 8) - should be outside triangle (0,0)-(10,0)-(0,10)
	// x+y <= 10 roughly
	idxOut := (8*10 + 8) * 4
	if fb.Pix[idxOut] != 0 {
		t.Errorf("FillTriangle filled outside point (8, 8)")
	}
}

func BenchmarkFillTriangle(b *testing.B) {
	fb := NewFrameBuffer(100, 100)
	c := color.RGBA{255, 255, 255, 255}
	v0 := rasterVertex{ScreenPos: mgl32.Vec2{10, 10}, OneOverW: 1, Depth: 0.5, Color: c}
	v1 := rasterVertex{ScreenPos: mgl32.Vec2{90, 10}, OneOverW: 1, Depth: 0.5, Color: c}
	v2 := rasterVertex{ScreenPos: mgl32.Vec2{50, 90}, OneOverW: 1, Depth: 0.5, Color: c}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fb.FillTriangle(v0, v1, v2, nil, nil, color.RGBA{255, 255, 255, 255})
	}
}
