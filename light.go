package q3d

import (
	"image/color"

	"github.com/go-gl/mathgl/mgl32"
)

// LightType defines the type of a light.
type LightType int

const (
	DirectionalLight LightType = iota
	PointLight
	Spotlight
)

// Light is a 3D light supporting intensity, color, attenuation, and direction.
type Light struct {
	Entity
	Type        LightType
	Direction   mgl32.Vec3
	Color       color.RGBA
	Intensity   float32
	Attenuation float32
	Cutoff      float32 // Cosine of the cutoff angle
}

// UpdateDirection updates the cached Direction vector based on the Entity's rotation.
func (l *Light) UpdateDirection() {
	l.Direction = l.Rotation.Rotate(mgl32.Vec3{0, 0, -1})
}

// Rotate rotates the light and updates its direction.
func (l *Light) Rotate(pitch, yaw, roll float32) {
	l.Entity.Rotate(pitch, yaw, roll)
	l.UpdateDirection()
}

// LookAt rotates the light to look at the target and updates its direction.
func (l *Light) LookAt(target mgl32.Vec3) {
	l.Entity.LookAt(target)
	l.UpdateDirection()
}

// CalculateLighting calculates the lighting for a given point and normal.
func CalculateLighting(point, normal mgl32.Vec3, baseColor color.RGBA, lights []Light, ambientLight color.RGBA) color.RGBA {
	// Convert base color to linear float (0.0 - 1.0)
	r := float32(baseColor.R) / 255.0
	g := float32(baseColor.G) / 255.0
	b := float32(baseColor.B) / 255.0

	// Ambient component
	ambientR := float32(ambientLight.R) / 255.0
	ambientG := float32(ambientLight.G) / 255.0
	ambientB := float32(ambientLight.B) / 255.0

	totalR := ambientR
	totalG := ambientG
	totalB := ambientB

	// Normalize normal
	n := normal.Normalize()

	for _, light := range lights {
		var attenuation float32 = 1.0
		var lightDir mgl32.Vec3
		var intensity float32 = light.Intensity

		// Get direction from cached field
		dir := light.Direction

		if light.Type == DirectionalLight {
			lightDir = dir.Mul(-1).Normalize()
		} else {
			// Point Light or Spotlight
			toLight := light.Position.Sub(point)
			dist := toLight.Len()
			lightDir = toLight.Normalize()

			// Simple linear attenuation
			attenuation = 1.0 / (1.0 + dist*dist*0.1)

			if light.Type == Spotlight {
				// Check if inside the cone
				// dir is the direction the spotlight is pointing
				// -lightDir is the vector from the light to the point
				theta := lightDir.Mul(-1).Dot(dir.Normalize())

				if theta > light.Cutoff {
					// Soft edge: linear falloff from center (1.0) to cutoff
					// Map theta from [Cutoff, 1.0] to [0.0, 1.0]
					spotIntensity := (theta - light.Cutoff) / (1.0 - light.Cutoff)
					attenuation *= spotIntensity
				} else {
					// Outside the cone
					attenuation = 0.0
				}
			}
		}

		// Diffuse (Lambertian)
		diffuse := maxFloatVal(n.Dot(lightDir), 0.0)

		// Light Color
		lr := float32(light.Color.R) / 255.0
		lg := float32(light.Color.G) / 255.0
		lb := float32(light.Color.B) / 255.0

		totalR += diffuse * lr * intensity * attenuation
		totalG += diffuse * lg * intensity * attenuation
		totalB += diffuse * lb * intensity * attenuation
	}

	// Multiply base color by total light
	finalR := r * totalR
	finalG := g * totalG
	finalB := b * totalB

	// Clamp
	return color.RGBA{
		R: uint8(clampFloat(finalR*255.0, 0, 255)),
		G: uint8(clampFloat(finalG*255.0, 0, 255)),
		B: uint8(clampFloat(finalB*255.0, 0, 255)),
		A: baseColor.A,
	}
}

func maxFloatVal(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func clampFloat(v, min, max float32) float32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
