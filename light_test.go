package q3d

import (
	"image/color"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestLight_UpdateDirection(t *testing.T) {
	l := &Light{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 0},
		},
		// Target is not a field in Light or Entity. Light has Direction.
		// LookAt updates Direction based on target.
	}
	// Manually set direction for testing UpdateDirection?
	// UpdateDirection uses Rotation to set Direction.
	// So we should set Rotation.
	l.Rotation = mgl32.QuatIdent()
	l.UpdateDirection()

	// Default rotation (identity) -> forward is (0, 0, -1)
	if !l.Direction.ApproxEqual(mgl32.Vec3{0, 0, -1}) {
		t.Errorf("UpdateDirection failed. Got %v", l.Direction)
	}
}

func TestLight_LookAt(t *testing.T) {
	l := &Light{
		Entity: Entity{
			Position: mgl32.Vec3{0, 0, 0},
		},
	}
	l.LookAt(mgl32.Vec3{1, 0, 0})

	// LookAt updates Rotation and then Direction.
	// Looking at (1,0,0) from (0,0,0) -> Direction should be (1,0,0)
	if !approxEqualVec3(l.Direction, mgl32.Vec3{1, 0, 0}, 1e-4) {
		t.Errorf("LookAt failed to update Direction. Got %v", l.Direction)
	}
}

func TestLight_Rotate(t *testing.T) {
	l := &Light{
		Entity: Entity{
			Rotation: mgl32.QuatIdent(),
		},
	}
	l.Rotate(0, mgl32.DegToRad(90), 0)

	if !approxEqualVec3(l.Direction, mgl32.Vec3{-1, 0, 0}, 1e-4) {
		t.Errorf("Rotate failed to update Direction. Got %v", l.Direction)
	}
}

func TestCalculateLighting(t *testing.T) {
	// Ambient only
	ambient := color.RGBA{50, 50, 50, 255}
	baseColor := color.RGBA{255, 255, 255, 255}

	res := CalculateLighting(mgl32.Vec3{0, 0, 0}, mgl32.Vec3{0, 1, 0}, baseColor, nil, ambient)

	// Should be just ambient * base
	// 50/255 * 255 = 50
	if res.R != 50 || res.G != 50 || res.B != 50 {
		t.Errorf("CalculateLighting ambient failed. Got %v", res)
	}

	// Directional Light
	lights := []Light{
		{
			Type:      DirectionalLight,
			Direction: mgl32.Vec3{0, -1, 0}, // Downwards
			Color:     color.RGBA{200, 200, 200, 255},
			Intensity: 1.0,
		},
	}

	// Surface normal upwards (0, 1, 0)
	// Dot(N, -L) = Dot((0,1,0), (0,1,0)) = 1.0
	// Result = Ambient + Diffuse
	// 50 + 200 = 250
	res = CalculateLighting(mgl32.Vec3{0, 0, 0}, mgl32.Vec3{0, 1, 0}, baseColor, lights, ambient)

	if res.R != 250 {
		t.Errorf("CalculateLighting directional failed. Got %v", res)
	}

	// Point Light
	lights = []Light{
		{
			Type:      PointLight,
			Entity:    Entity{Position: mgl32.Vec3{0, 2, 0}},
			Color:     color.RGBA{200, 200, 200, 255},
			Intensity: 1.0,
		},
	}
	// Distance = 2. Attenuation = 1 / (1 + 4*0.1) = 1 / 1.4 = 0.714
	// Diffuse = 1.0
	// Light = 200 * 0.714 = 142.8
	// Total = 50 + 142 = 192
	res = CalculateLighting(mgl32.Vec3{0, 0, 0}, mgl32.Vec3{0, 1, 0}, baseColor, lights, ambient)
	if res.R < 190 || res.R > 195 {
		t.Errorf("CalculateLighting point failed. Got %v", res)
	}

	// Spotlight
	lights = []Light{
		{
			Type:      Spotlight,
			Entity:    Entity{Position: mgl32.Vec3{0, 2, 0}},
			Direction: mgl32.Vec3{0, -1, 0},
			Color:     color.RGBA{200, 200, 200, 255},
			Intensity: 1.0,
			Cutoff:    0.9, // Cosine of angle
		},
	}
	// Inside cone (directly below)
	// Theta = Dot(-LightDir, Dir) = Dot((0,1,0), (0,-1,0)) = -1 ??
	// Wait. lightDir is vector from light to point? No, from point to light?
	// In CalculateLighting:
	// toLight := light.Position.Sub(point) -> (0,2,0) - (0,0,0) = (0,2,0). Normalized = (0,1,0).
	// lightDir = (0,1,0).
	// theta := lightDir.Mul(-1).Dot(dir.Normalize())
	// lightDir.Mul(-1) = (0,-1,0).
	// dir = (0,-1,0).
	// Dot = 1.0.
	// 1.0 > 0.9. Inside.
	// Intensity = (1.0 - 0.9) / (1.0 - 0.9) = 1.0.
	// Attenuation same as point light.
	res = CalculateLighting(mgl32.Vec3{0, 0, 0}, mgl32.Vec3{0, 1, 0}, baseColor, lights, ambient)
	if res.R < 190 || res.R > 195 {
		t.Errorf("CalculateLighting spotlight inside failed. Got %v", res)
	}

	// Outside cone
	// Point at (2, 0, 0).
	// toLight = (-2, 2, 0). Dist = sqrt(8) = 2.82.
	// lightDir = (-0.707, 0.707, 0).
	// lightDir.Mul(-1) = (0.707, -0.707, 0).
	// dir = (0, -1, 0).
	// Dot = 0.707.
	// 0.707 < 0.9. Outside.
	res = CalculateLighting(mgl32.Vec3{2, 0, 0}, mgl32.Vec3{0, 1, 0}, baseColor, lights, ambient)
	if res.R != 50 {
		t.Errorf("CalculateLighting spotlight outside failed. Got %v", res)
	}
}

func TestMathHelpers(t *testing.T) {
	if maxFloatVal(1.0, 2.0) != 2.0 {
		t.Errorf("maxFloatVal(1.0, 2.0) failed")
	}
	if maxFloatVal(2.0, 1.0) != 2.0 {
		t.Errorf("maxFloatVal(2.0, 1.0) failed")
	}

	if clampFloat(0.5, 0.0, 1.0) != 0.5 {
		t.Errorf("clampFloat(0.5) failed")
	}
	if clampFloat(-0.5, 0.0, 1.0) != 0.0 {
		t.Errorf("clampFloat(-0.5) failed")
	}
	if clampFloat(1.5, 0.0, 1.0) != 1.0 {
		t.Errorf("clampFloat(1.5) failed")
	}
}
