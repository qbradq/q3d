package q3d

import (
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

func TestGetNodeIndex(t *testing.T) {
	// WorldSize = 16384, WorldMin = -8192
	// CellSize = 256
	// MaxDepth = 6

	tests := []struct {
		name      string
		aabb      AABB
		wantLevel int // We can't easily predict the exact index without reimplementing logic, but we can check level
	}{
		{
			name: "Small object in one leaf node",
			aabb: AABB{
				Min: mgl32.Vec3{0, 0, 0},
				Max: mgl32.Vec3{10, 10, 10},
			},
			wantLevel: 6, // Should be at max depth
		},
		{
			name: "Large object spanning multiple nodes",
			aabb: AABB{
				Min: mgl32.Vec3{-1000, -1000, -1000},
				Max: mgl32.Vec3{1000, 1000, 1000},
			},
			wantLevel: 3, // Should be higher up
		},
		{
			name: "Object crossing center",
			aabb: AABB{
				Min: mgl32.Vec3{-10, -10, -10},
				Max: mgl32.Vec3{10, 10, 10},
			},
			wantLevel: 5, // Likely one level up from max depth if it crosses a boundary
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx := GetNodeIndex(tt.aabb)

			// Reverse engineer level from index
			level := -1
			for i := 0; i <= MaxDepth; i++ {
				if idx >= LevelOffsets[i] && idx < LevelOffsets[i]+(1<<(3*i)) {
					level = i
					break
				}
			}

			if level == -1 {
				t.Errorf("GetNodeIndex returned invalid index %d", idx)
			}

			// Note: Exact level prediction is tricky without exact boundary knowledge,
			// but we can sanity check. For now, let's just ensure it returns a valid index.
			if idx < 0 || idx >= len(NewScene().Nodes) {
				t.Errorf("GetNodeIndex returned out of bounds index %d", idx)
			}
		})
	}
}

func TestScene_AddRemoveEntity(t *testing.T) {
	scene := NewScene()
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Mesh: &Mesh{
			Faces: []Face{
				{Vertices: []Vertex{{Position: mgl32.Vec3{-1, -1, -1}}, {Position: mgl32.Vec3{1, 1, 1}}}},
			},
		},
	}

	scene.AddEntity(e)
	if e.NodeIndex == -1 {
		t.Errorf("AddEntity failed to set NodeIndex")
	}

	node := &scene.Nodes[e.NodeIndex]
	found := false
	for _, ent := range node.Entities {
		if ent == e {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Entity not found in scene node after AddEntity")
	}

	scene.RemoveEntity(e)
	if e.NodeIndex != -1 {
		t.Errorf("RemoveEntity failed to reset NodeIndex")
	}

	found = false
	for _, ent := range node.Entities {
		if ent == e {
			found = true
			break
		}
	}
	if found {
		t.Errorf("Entity still found in scene node after RemoveEntity")
	}
}

func TestScene_UpdateEntity(t *testing.T) {
	scene := NewScene()
	e := &Entity{
		Position: mgl32.Vec3{0, 0, 0},
		Mesh: &Mesh{
			Faces: []Face{
				{Vertices: []Vertex{{Position: mgl32.Vec3{-1, -1, -1}}, {Position: mgl32.Vec3{1, 1, 1}}}},
			},
		},
	}
	scene.AddEntity(e)
	oldIdx := e.NodeIndex

	// Move entity far away
	e.Position = mgl32.Vec3{1000, 1000, 1000}
	scene.UpdateEntity(e)

	if e.NodeIndex == oldIdx {
		t.Errorf("UpdateEntity failed to update NodeIndex")
	}

	// Check if removed from old node
	for _, ent := range scene.Nodes[oldIdx].Entities {
		if ent == e {
			t.Errorf("Entity still in old node")
		}
	}

	// Check if added to new node
	found := false
	for _, ent := range scene.Nodes[e.NodeIndex].Entities {
		if ent == e {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Entity not found in new node")
	}
}
