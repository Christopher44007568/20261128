package render

import (
	"math"

	"rocklod/internal/geom"
)

type shadowMap struct {
	res    int
	depth  []float64
	center geom.Vec3
	right  geom.Vec3
	up     geom.Vec3
	light  geom.Vec3
	radius float64
	bias   float64
}

func buildShadowMap(mesh *geom.Mesh, light geom.Vec3, res int) *shadowMap {
	if mesh == nil || len(mesh.Vertices) == 0 {
		return nil
	}
	light = light.Normalize()
	right := geom.V3(0, 1, 0).Cross(light)
	if right.Len() < 1e-6 {
		right = geom.V3(1, 0, 0).Cross(light)
	}
	right = right.Normalize()
	up := light.Cross(right).Normalize()
	radius := mesh.Sphere.Radius * 1.22
	if radius < 1e-6 {
		radius = 1
	}
	s := &shadowMap{
		res:    res,
		depth:  make([]float64, res*res),
		center: mesh.Sphere.Center,
		right:  right,
		up:     up,
		light:  light,
		radius: radius,
		bias:   radius * 0.014,
	}
	for i := range s.depth {
		s.depth[i] = math.Inf(1)
	}
	uv := make([][2]float64, len(mesh.Vertices))
	depths := make([]float64, len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		u := v.Sub(s.center).Dot(s.right) / radius
		w := v.Sub(s.center).Dot(s.up) / radius
		uv[i] = [2]float64{(u + 1) * 0.5 * float64(res-1), (w + 1) * 0.5 * float64(res-1)}
		depths[i] = v.Sub(s.center).Dot(s.light.Mul(-1))
	}
	for i := 0; i+2 < len(mesh.Indices); i += 3 {
		a, b, c := mesh.Indices[i], mesh.Indices[i+1], mesh.Indices[i+2]
		s.raster(a, b, c, uv, depths)
	}
	return s
}

func (s *shadowMap) raster(ia, ib, ic int, uv [][2]float64, depths []float64) {
	a, b, c := uv[ia], uv[ib], uv[ic]
	denom := (b[1]-c[1])*(a[0]-c[0]) + (c[0]-b[0])*(a[1]-c[1])
	if math.Abs(denom) < 1e-10 {
		return
	}
	minX := int(math.Floor(math.Min(a[0], math.Min(b[0], c[0]))))
	maxX := int(math.Ceil(math.Max(a[0], math.Max(b[0], c[0]))))
	minY := int(math.Floor(math.Min(a[1], math.Min(b[1], c[1]))))
	maxY := int(math.Ceil(math.Max(a[1], math.Max(b[1], c[1]))))
	minX, maxX = clampInt(minX, 0, s.res-1), clampInt(maxX, 0, s.res-1)
	minY, maxY = clampInt(minY, 0, s.res-1), clampInt(maxY, 0, s.res-1)
	da, db, dc := depths[ia], depths[ib], depths[ic]
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			l0 := ((b[1]-c[1])*(px-c[0]) + (c[0]-b[0])*(py-c[1])) / denom
			l1 := ((c[1]-a[1])*(px-c[0]) + (a[0]-c[0])*(py-c[1])) / denom
			l2 := 1 - l0 - l1
			if l0 < -1e-5 || l1 < -1e-5 || l2 < -1e-5 {
				continue
			}
			d := l0*da + l1*db + l2*dc
			idx := y*s.res + x
			if d < s.depth[idx] {
				s.depth[idx] = d
			}
		}
	}
}

func (s *shadowMap) Sample(world geom.Vec3, light geom.Vec3) float64 {
	rel := world.Sub(s.center)
	u := rel.Dot(s.right) / s.radius
	v := rel.Dot(s.up) / s.radius
	if math.Abs(u) > 1 || math.Abs(v) > 1 {
		return 0
	}
	depth := rel.Dot(light.Mul(-1))
	tx, ty := 1.6/float64(s.res), 1.6/float64(s.res)
	offsets := [][2]float64{
		{0, 0}, {-tx, -ty}, {tx, -ty}, {-tx, ty}, {tx, ty},
	}
	shadowed := 0.0
	for _, off := range offsets {
		uu := (u + off[0] + 1) * 0.5 * float64(s.res-1)
		vv := (v + off[1] + 1) * 0.5 * float64(s.res-1)
		x, y := clampInt(int(math.Round(uu)), 0, s.res-1), clampInt(int(math.Round(vv)), 0, s.res-1)
		stored := s.depth[y*s.res+x]
		if !math.IsInf(stored, 1) && depth > stored+s.bias {
			shadowed += 1
		}
	}
	return shadowed / float64(len(offsets))
}
