package q3d

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestEntity_Movement(t *testing.T) {
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Rotation: mgl32.QuatIdent(),
	}

	// Default forward is (0, 0, -1)

	e.MoveForward(1.0, false)
	if !e.Position.ApproxEqual(mgl32.Vec3{0, 0, -1}) {
		t.Errorf("MoveForward failed. Got %v", e.Position)
	}

	// Test lockToXZ
	e.Rotation = mgl32.QuatRotate(mgl32.DegToRad(45), mgl32.Vec3{1, 0, 0}) // Pitch 45 deg
	// Forward would be (0, 0.707, -0.707)
	// With lockToXZ, should be (0, 0, -1)
	e.Position = mgl32.Vec3{0, 0, 0}
	e.MoveForward(1.0, true)
	if !approxEqualVec3(e.Position, mgl32.Vec3{0, 0, -1}, 1e-4) {
		t.Errorf("MoveForward locked failed. Got %v", e.Position)
	}
}

func TestEntity_Movement_Cumulative(t *testing.T) {
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Rotation: mgl32.QuatIdent(),
	}

	// Default forward is (0, 0, -1)

	e.MoveForward(1.0, false)
	if !e.Position.ApproxEqual(mgl32.Vec3{0, 0, -1}) {
		t.Errorf("MoveForward failed. Got %v", e.Position)
	}

	e.MoveBackward(1.0, false)
	if !e.Position.ApproxEqual(mgl32.Vec3{0, 0, 0}) {
		t.Errorf("MoveBackward failed. Got %v", e.Position)
	}

	e.StrafeRight(1.0, false)
	if !e.Position.ApproxEqual(mgl32.Vec3{1, 0, 0}) {
		t.Errorf("StrafeRight failed. Got %v", e.Position)
	}

	e.StrafeLeft(1.0, false)
	if !e.Position.ApproxEqual(mgl32.Vec3{0, 0, 0}) {
		t.Errorf("StrafeLeft failed. Got %v", e.Position)
	}
}

func TestEntity_LookAt(t *testing.T) {
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Rotation: mgl32.QuatIdent(),
	}

	// Look at point on positive X axis
	e.LookAt(mgl32.Vec3{1, 0, 0})

	// Forward vector is rotated (0, 0, -1)
	forward := e.Rotation.Rotate(mgl32.Vec3{0, 0, -1})

	// Should be pointing towards (1, 0, 0)
	if !approxEqualVec3(forward, mgl32.Vec3{1, 0, 0}, 1e-4) {
		t.Errorf("LookAt failed. Forward = %v", forward)
	}
}

func TestEntity_Rotate(t *testing.T) {
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Rotation: mgl32.QuatIdent(),
	}

	// Rotate 90 degrees around Y axis (Yaw)
	e.Rotate(0, mgl32.DegToRad(90), 0)

	forward := e.Rotation.Rotate(mgl32.Vec3{0, 0, -1})

	// Rotating (0,0,-1) 90 deg around Y should give (-1, 0, 0) or (1, 0, 0) depending on handedness
	// mathgl RotateY is CCW looking down Y.
	// (0,0,-1) -> (-1, 0, 0)
	if !approxEqualVec3(forward, mgl32.Vec3{-1, 0, 0}, 1e-4) {
		t.Errorf("Rotate failed. Forward = %v", forward)
	}
}

func TestAABB_Intersects(t *testing.T) {
	b1 := AABB{Min: mgl32.Vec3{0, 0, 0}, Max: mgl32.Vec3{1, 1, 1}}
	b2 := AABB{Min: mgl32.Vec3{0.5, 0.5, 0.5}, Max: mgl32.Vec3{1.5, 1.5, 1.5}}
	b3 := AABB{Min: mgl32.Vec3{2, 2, 2}, Max: mgl32.Vec3{3, 3, 3}}

	if !b1.Intersects(b2) {
		t.Errorf("b1 should intersect b2")
	}
	if b1.Intersects(b3) {
		t.Errorf("b1 should not intersect b3")
	}
}
