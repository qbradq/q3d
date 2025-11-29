package q3d

import (
	"image/color"
	"math/bits"
)

const (
	WorldSize = 16384.0
	WorldMin  = -8192.0
	MaxDepth  = 6 // Leaf size = 16384 / 2^6 = 256
)

var LevelOffsets [MaxDepth + 1]int

func init() {
	offset := 0
	for i := 0; i <= MaxDepth; i++ {
		LevelOffsets[i] = offset
		offset += 1 << (3 * i) // 8^i
	}
}

// Scene maintains a collection of entities organized in a linear octree.
type Scene struct {
	Nodes        []Node
	AmbientLight color.RGBA
}

type Node struct {
	Entities []*Entity
}

// NewScene creates a new scene.
func NewScene() *Scene {
	// Total nodes = LevelOffsets[MaxDepth] + 8^MaxDepth
	// For Depth 6: 1 + 8 + 64 + 512 + 4096 + 32768 + 262144 = 299593
	totalNodes := LevelOffsets[MaxDepth] + (1 << (3 * MaxDepth))
	return &Scene{
		Nodes: make([]Node, totalNodes),
	}
}

// AddEntity adds an entity to the scene.
func (s *Scene) AddEntity(e *Entity) {
	e.ComputeAABB()
	aabb := e.WorldAABB()
	idx := GetNodeIndex(aabb)

	s.Nodes[idx].Entities = append(s.Nodes[idx].Entities, e)
	e.NodeIndex = idx
}

// RemoveEntity removes an entity from the scene.
func (s *Scene) RemoveEntity(e *Entity) {
	if e.NodeIndex < 0 || e.NodeIndex >= len(s.Nodes) {
		return
	}

	node := &s.Nodes[e.NodeIndex]
	for i, ent := range node.Entities {
		if ent == e {
			// Fast remove (swap with last)
			lastIdx := len(node.Entities) - 1
			node.Entities[i] = node.Entities[lastIdx]
			node.Entities = node.Entities[:lastIdx]
			e.NodeIndex = -1
			return
		}
	}
}

// UpdateEntity updates the entity's position in the octree.
func (s *Scene) UpdateEntity(e *Entity) {
	// Assuming CachedAABB is already computed or doesn't need recomputing if mesh didn't change.
	// But WorldAABB depends on Position, which likely changed.
	// e.ComputeAABB() // Only needed if mesh/rotation changed (which we ignore now)

	aabb := e.WorldAABB()
	newIdx := GetNodeIndex(aabb)

	if newIdx != e.NodeIndex {
		s.RemoveEntity(e)
		s.Nodes[newIdx].Entities = append(s.Nodes[newIdx].Entities, e)
		e.NodeIndex = newIdx
	}
}

// GetNodeIndex calculates the linear octree index for the given AABB.
func GetNodeIndex(aabb AABB) int {
	// Normalize coordinates to 0..63 (for Depth 6)
	// Grid cell size at max depth = 256
	const cellSize = 256.0
	const maxCoord = 63 // 2^6 - 1

	minX := int((aabb.Min[0] - WorldMin) / cellSize)
	minY := int((aabb.Min[1] - WorldMin) / cellSize)
	minZ := int((aabb.Min[2] - WorldMin) / cellSize)

	maxX := int((aabb.Max[0] - WorldMin) / cellSize)
	maxY := int((aabb.Max[1] - WorldMin) / cellSize)
	maxZ := int((aabb.Max[2] - WorldMin) / cellSize)

	// Clamp to world bounds
	minX = clampInt(minX, 0, maxCoord)
	minY = clampInt(minY, 0, maxCoord)
	minZ = clampInt(minZ, 0, maxCoord)
	maxX = clampInt(maxX, 0, maxCoord)
	maxY = clampInt(maxY, 0, maxCoord)
	maxZ = clampInt(maxZ, 0, maxCoord)

	// Calculate Morton codes
	mMin := morton3(uint32(minX), uint32(minY), uint32(minZ))
	mMax := morton3(uint32(maxX), uint32(maxY), uint32(maxZ))

	// XOR to find the highest differing bit
	xor := mMin ^ mMax

	level := MaxDepth
	if xor != 0 {
		// Find the highest set bit index (0-based)
		msb := bits.Len32(xor) - 1
		// Each level adds 3 bits.
		// If msb is 0, 1, 2 -> shift 1 (3 bits) -> Level 5
		// If msb is 17 -> shift 6 (18 bits) -> Level 0
		shift := (msb / 3) + 1
		level = MaxDepth - shift

		// Shift the code to get the parent node index
		mMin >>= (shift * 3)
	}

	return LevelOffsets[level] + int(mMin)
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// morton3 calculates the 18-bit Morton code for 3 6-bit coordinates.
func morton3(x, y, z uint32) uint32 {
	return (part1by2(z) << 2) + (part1by2(y) << 1) + part1by2(x)
}

// part1by2 spreads the lower 10 bits of n to 30 bits with 2 zeros between each bit.
// We only need 6 bits spread to 18, so this is sufficient.
func part1by2(n uint32) uint32 {
	n &= 0x000003ff
	n = (n ^ (n << 16)) & 0xff0000ff
	n = (n ^ (n << 8)) & 0x0300f00f
	n = (n ^ (n << 4)) & 0x030c30c3
	n = (n ^ (n << 2)) & 0x09249249
	return n
}
