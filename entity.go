package q3d

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// Entity is a generic entity in 3D space that may or may not be visible.
type Entity struct {
	Position   mgl32.Vec3
	Rotation   mgl32.Quat
	Mesh       *Mesh
	CachedAABB AABB
	NodeIndex  int
}

// ... (MoveForward, MoveBackward, StrafeRight, StrafeLeft, Rotate, LookAt methods remain unchanged)

// AABB represents an Axis-Aligned Bounding Box.
type AABB struct {
	Min mgl32.Vec3
	Max mgl32.Vec3
}

// Intersects returns true if this AABB intersects with another AABB.
func (b AABB) Intersects(other AABB) bool {
	return (b.Min[0] <= other.Max[0] && b.Max[0] >= other.Min[0]) &&
		(b.Min[1] <= other.Max[1] && b.Max[1] >= other.Min[1]) &&
		(b.Min[2] <= other.Max[2] && b.Max[2] >= other.Min[2])
}

// Translate returns a new AABB translated by the given vector.
func (b AABB) Translate(v mgl32.Vec3) AABB {
	return AABB{
		Min: b.Min.Add(v),
		Max: b.Max.Add(v),
	}
}

// ComputeAABB calculates the local-space AABB for the entity and caches it.
// This ignores rotation, assuming the AABB is fixed relative to the model.
func (e *Entity) ComputeAABB() {
	if e.Mesh == nil || len(e.Mesh.Faces) == 0 {
		e.CachedAABB = AABB{Min: mgl32.Vec3{0, 0, 0}, Max: mgl32.Vec3{0, 0, 0}}
		return
	}

	// Initialize min/max with very large/small values
	min := mgl32.Vec3{float32(math.Inf(1)), float32(math.Inf(1)), float32(math.Inf(1))}
	max := mgl32.Vec3{float32(math.Inf(-1)), float32(math.Inf(-1)), float32(math.Inf(-1))}

	for _, face := range e.Mesh.Faces {
		for _, v := range face.Vertices {
			p := v.Position
			if p[0] < min[0] {
				min[0] = p[0]
			}
			if p[1] < min[1] {
				min[1] = p[1]
			}
			if p[2] < min[2] {
				min[2] = p[2]
			}
			if p[0] > max[0] {
				max[0] = p[0]
			}
			if p[1] > max[1] {
				max[1] = p[1]
			}
			if p[2] > max[2] {
				max[2] = p[2]
			}
		}
	}

	e.CachedAABB = AABB{Min: min, Max: max}
}

// WorldAABB returns the cached AABB translated to the entity's world position.
func (e *Entity) WorldAABB() AABB {
	return e.CachedAABB.Translate(e.Position)
}

// MoveForward moves the entity forward.
func (e *Entity) MoveForward(distance float32, lockToXZ bool) {
	forward := e.Rotation.Rotate(mgl32.Vec3{0, 0, -1})
	if lockToXZ {
		forward[1] = 0
		forward = forward.Normalize()
	}
	e.Position = e.Position.Add(forward.Mul(distance))
}

// MoveBackward moves the entity backward.
func (e *Entity) MoveBackward(distance float32, lockToXZ bool) {
	e.MoveForward(-distance, lockToXZ)
}

// StrafeRight moves the entity right.
func (e *Entity) StrafeRight(distance float32, lockToXZ bool) {
	right := e.Rotation.Rotate(mgl32.Vec3{1, 0, 0})
	if lockToXZ {
		right[1] = 0
		right = right.Normalize()
	}
	e.Position = e.Position.Add(right.Mul(distance))
}

// StrafeLeft moves the entity left.
func (e *Entity) StrafeLeft(distance float32, lockToXZ bool) {
	e.StrafeRight(-distance, lockToXZ)
}

// Rotate rotates the entity.
// Pitch is rotation around the local X axis.
// Yaw is rotation around the world Y axis.
// Roll is rotation around the local Z axis.
func (e *Entity) Rotate(pitch, yaw, roll float32) {
	// Yaw is a rotation around the world's Y axis. We apply it globally (pre-multiply).
	yawQuat := mgl32.QuatRotate(yaw, mgl32.Vec3{0, 1, 0})
	e.Rotation = yawQuat.Mul(e.Rotation)

	// Pitch is a rotation around the camera's local X axis. We apply it locally (post-multiply).
	pitchQuat := mgl32.QuatRotate(pitch, mgl32.Vec3{1, 0, 0})
	e.Rotation = e.Rotation.Mul(pitchQuat)

	// Roll is a rotation around the camera's local Z axis. We apply it locally (post-multiply).
	rollQuat := mgl32.QuatRotate(roll, mgl32.Vec3{0, 0, 1})
	e.Rotation = e.Rotation.Mul(rollQuat)

	e.Rotation = e.Rotation.Normalize()
}

// LookAt updates the rotation to face the entity toward the given vector.
func (e *Entity) LookAt(target mgl32.Vec3) {
	// This creates a view matrix. The rotation part is the inverse of the camera's world rotation.
	viewMatrix := mgl32.LookAtV(e.Position, target, mgl32.Vec3{0, 1, 0})
	// We want the world rotation, so we need to inverse the rotation part of the view matrix.
	e.Rotation = mgl32.Mat4ToQuat(viewMatrix).Inverse()
}
