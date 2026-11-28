// Package mesh defines the indexed triangle mesh used by the weathering
// pipeline. Positions are welded so adjacency driven quantities (normals,
// curvature) ignore UV borders, while UVs stay per corner and therefore keep
// the deliberately split UV islands / seams.
package mesh

import (
	"math"
	"sort"

	"weathering/internal/math32"
)

// UV is a two component texture coordinate.
type UV struct {
	U, V float32
}

// Mesh is an indexed triangle soup with per-corner UVs.
type Mesh struct {
	Positions []math32.Vec3 // unique, welded positions
	Normals   []math32.Vec3 // per welded position, area weighted
	Curvature []float32     // signed Laplacian curvature per position

	CornerPos [][3]int // per triangle: 3 welded position indices
	CornerUV  [][3]UV  // per triangle: 3 per-corner UVs

	Min math32.Vec3
	Max math32.Vec3
}

type posKey struct{ x, y, z int64 }

// weldScale quantizes positions for welding; dimensions are O(1) and grid
// spacing O(0.1), so 1e5 keeps shared edges identical without merging cells.
const weldScale = 1e5

func keyFor(p math32.Vec3) posKey {
	return posKey{
		int64(math.Round(float64(p.X) * weldScale)),
		int64(math.Round(float64(p.Y) * weldScale)),
		int64(math.Round(float64(p.Z) * weldScale)),
	}
}

// Builder accumulates triangles and welds identical positions.
type Builder struct {
	pos []math32.Vec3
	idx map[posKey]int

	facePos [][3]int
	faceUV  [][3]UV
}

// NewBuilder returns an empty mesh builder.
func NewBuilder() *Builder {
	return &Builder{idx: make(map[posKey]int)}
}

func (b *Builder) addPos(p math32.Vec3) int {
	k := keyFor(p)
	if id, ok := b.idx[k]; ok {
		return id
	}
	id := len(b.pos)
	b.pos = append(b.pos, p)
	b.idx[k] = id
	return id
}

// Triangle adds one triangle with per-corner UVs.
func (b *Builder) Triangle(a, c, d math32.Vec3, uva, uvc, uvd UV) {
	ia := b.addPos(a)
	ib := b.addPos(c)
	ic := b.addPos(d)
	b.facePos = append(b.facePos, [3]int{ia, ib, ic})
	b.faceUV = append(b.faceUV, [3]UV{uva, uvc, uvd})
}

// Build finalizes the mesh, computing bounds, normals and curvature.
func (b *Builder) Build() *Mesh {
	m := &Mesh{
		Positions: b.pos,
		CornerPos: b.facePos,
		CornerUV:  b.faceUV,
	}
	m.Min = math32.Vec3{X: math.MaxFloat32, Y: math.MaxFloat32, Z: math.MaxFloat32}
	m.Max = math32.Vec3{X: -math.MaxFloat32, Y: -math.MaxFloat32, Z: -math.MaxFloat32}
	for _, p := range m.Positions {
		m.Min = math32.Vec3{
			X: min(m.Min.X, p.X), Y: min(m.Min.Y, p.Y), Z: min(m.Min.Z, p.Z),
		}
		m.Max = math32.Vec3{
			X: max(m.Max.X, p.X), Y: max(m.Max.Y, p.Y), Z: max(m.Max.Z, p.Z),
		}
	}
	m.computeNormals()
	m.computeCurvature()
	return m
}

func (m *Mesh) computeNormals() {
	acc := make([]math32.Vec3, len(m.Positions))
	for _, f := range m.CornerPos {
		a, b, c := m.Positions[f[0]], m.Positions[f[1]], m.Positions[f[2]]
		n := math32.Cross(math32.Sub(b, a), math32.Sub(c, a))
		acc[f[0]] = math32.Add(acc[f[0]], n)
		acc[f[1]] = math32.Add(acc[f[1]], n)
		acc[f[2]] = math32.Add(acc[f[2]], n)
	}
	m.Normals = make([]math32.Vec3, len(m.Positions))
	for i, n := range acc {
		m.Normals[i] = math32.Normalize(n)
	}
}

// computeCurvature evaluates the uniform Laplacian L = mean(neighbors) - p and
// stores its signed projection onto the outward normal. With outward normals
// the value is negative on convex features (box edges) and positive in dents.
func (m *Mesh) computeCurvature() {
	adjSet := make(map[int]map[int]struct{}, len(m.Positions))
	for _, f := range m.CornerPos {
		for i := 0; i < 3; i++ {
			a, b := f[i], f[(i+1)%3]
			if adjSet[a] == nil {
				adjSet[a] = make(map[int]struct{})
			}
			if adjSet[b] == nil {
				adjSet[b] = make(map[int]struct{})
			}
			adjSet[a][b] = struct{}{}
			adjSet[b][a] = struct{}{}
		}
	}
	// Materialize deterministic, index-sorted neighbor lists so results never
	// depend on Go's randomized map iteration order.
	adj := make([][]int, len(m.Positions))
	for v, set := range adjSet {
		list := make([]int, 0, len(set))
		for n := range set {
			list = append(list, n)
		}
		sort.Ints(list)
		adj[v] = list
	}
	m.Curvature = make([]float32, len(m.Positions))
	for i, p := range m.Positions {
		if len(adj[i]) == 0 {
			continue
		}
		var avg math32.Vec3
		for _, j := range adj[i] {
			avg = math32.Add(avg, m.Positions[j])
		}
		avg = math32.Scale(avg, 1/float32(len(adj[i])))
		lap := math32.Sub(avg, p)
		m.Curvature[i] = math32.Dot(lap, m.Normals[i])
	}
}

// TriCount reports the number of triangles.
func (m *Mesh) TriCount() int { return len(m.CornerPos) }
