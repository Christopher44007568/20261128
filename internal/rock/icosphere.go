package rock

import (
	"math"

	"rocklod/internal/geom"
)

type icoFace [3]int

type icoEdge struct{ a, b int }

func icosphere(level int) ([]geom.Vec3, []int) {
	t := (1 + math.Sqrt(5)) / 2
	verts := []geom.Vec3{
		geom.V3(-1, t, 0), geom.V3(1, t, 0), geom.V3(-1, -t, 0), geom.V3(1, -t, 0),
		geom.V3(0, -1, t), geom.V3(0, 1, t), geom.V3(0, -1, -t), geom.V3(0, 1, -t),
		geom.V3(t, 0, -1), geom.V3(t, 0, 1), geom.V3(-t, 0, -1), geom.V3(-t, 0, 1),
	}
	for i := range verts {
		verts[i] = verts[i].Normalize()
	}
	faces := []icoFace{
		{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11},
		{1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8},
		{3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9},
		{4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1},
	}
	cache := make(map[icoEdge]int)
	for level > 0 {
		next := make([]icoFace, 0, len(faces)*4)
		for _, f := range faces {
			ab := midpoint(&verts, cache, f[0], f[1])
			bc := midpoint(&verts, cache, f[1], f[2])
			ca := midpoint(&verts, cache, f[2], f[0])
			next = append(next,
				icoFace{f[0], ab, ca},
				icoFace{f[1], bc, ab},
				icoFace{f[2], ca, bc},
				icoFace{ab, bc, ca},
			)
		}
		faces = next
		level--
	}
	indices := make([]int, 0, len(faces)*3)
	for _, f := range faces {
		indices = append(indices, f[0], f[1], f[2])
	}
	return verts, indices
}

func midpoint(verts *[]geom.Vec3, cache map[icoEdge]int, a, b int) int {
	if a > b {
		a, b = b, a
	}
	key := icoEdge{a: a, b: b}
	if i, ok := cache[key]; ok {
		return i
	}
	p := (*verts)[a].Add((*verts)[b]).Mul(0.5).Normalize()
	*verts = append(*verts, p)
	i := len(*verts) - 1
	cache[key] = i
	return i
}
