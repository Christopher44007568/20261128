package main

import "math"

// ShadowMap is a single-cascade depth target in normalized [0,1] depth.
type ShadowMap struct {
	Size  int
	Depth []float64
}

func newShadowMap(size int) *ShadowMap {
	m := &ShadowMap{Size: size, Depth: make([]float64, size*size)}
	for i := range m.Depth {
		m.Depth[i] = farDepth
	}
	return m
}

// farDepth is a sentinel beyond the normalized [0,1] range so empty texels
// never satisfy the receiver-closer shadow test.
const farDepth = 2.0

func (m *ShadowMap) idx(x, y int) int { return y*m.Size + x }

// sample returns normalized depth and whether uv is inside the map.
func (m *ShadowMap) sample(u, v float64) (float64, bool) {
	x := int(u * float64(m.Size))
	y := int((1 - v) * float64(m.Size))
	if x < 0 || y < 0 || x >= m.Size || y >= m.Size {
		return 1, false
	}
	return m.Depth[m.idx(x, y)], true
}

type hVertex struct {
	pos Vec3 // NDC x,y in [-1,1], z in [0,1]
	vz  float64
}

func clipTriangle(a, b, c hVertex) []hVertex {
	poly := []hVertex{a, b, c}
	planes := [][2]float64{
		{-1, -1}, {1, -1}, // x >= -1, x <= 1
		{-1, 1}, {1, 1}, // y >= -1, y <= 1
		{0, 2}, {1, 2}, // z >= 0, z <= 1
	}
	for _, pl := range planes {
		sign, axis := pl[0], int(pl[1])
		inside := func(v hVertex) bool {
			val := v.pos.X
			if axis == 1 {
				val = v.pos.Y
			} else if axis == 2 {
				val = v.pos.Z
			}
			if sign < 0 {
				return val >= -1
			}
			return val <= 1
		}
		var out []hVertex
		n := len(poly)
		for i := 0; i < n; i++ {
			cur := poly[i]
			prev := poly[(i+n-1)%n]
			curIn, prevIn := inside(cur), inside(prev)
			val := func(v hVertex) float64 {
				if axis == 2 {
					return v.pos.Z
				}
				if axis == 1 {
					return v.pos.Y
				}
				return v.pos.X
			}
			if curIn {
				if !prevIn {
					t := (-1 - val(prev)) / (val(cur) - val(prev))
					if sign > 0 {
						t = (1 - val(prev)) / (val(cur) - val(prev))
					}
					out = append(out, lerpH(prev, cur, t))
				}
				out = append(out, cur)
			} else if prevIn {
				t := (-1 - val(prev)) / (val(cur) - val(prev))
				if sign > 0 {
					t = (1 - val(prev)) / (val(cur) - val(prev))
				}
				out = append(out, lerpH(prev, cur, t))
			}
		}
		poly = out
		if len(poly) == 0 {
			return nil
		}
	}
	return poly
}

func lerpH(a, b hVertex, t float64) hVertex {
	return hVertex{
		pos: Vec3{lerp(a.pos.X, b.pos.X, t), lerp(a.pos.Y, b.pos.Y, t), lerp(a.pos.Z, b.pos.Z, t)},
		vz:  lerp(a.vz, b.vz, t),
	}
}

// RenderShadowMap rasterizes the scene triangles into one cascade.
func RenderShadowMap(c *Cascade, tris []Tri, mapSize int) {
	sm := newShadowMap(mapSize)
	inv := 1.0 / float64(mapSize)

	for _, t := range tris {
		hv := [3]hVertex{}
		for k := 0; k < 3; k++ {
			ndc := c.Vp.transformPoint(t.V[k])
			view := c.View.transformPoint(t.V[k])
			hv[k] = hVertex{ndc, view.Z}
		}
		poly := clipTriangle(hv[0], hv[1], hv[2])
		for i := 2; i < len(poly); i++ {
			fillTriangleShadow(sm, poly[0], poly[i-1], poly[i], t.N, c, inv)
		}
	}
	c.ShadowMap = sm
}

func fillTriangleShadow(sm *ShadowMap, a, b, cc hVertex, normal Vec3, c *Cascade, inv float64) {
	size := sm.Size
	toScreen := func(p hVertex) (float64, float64, float64) {
		return (p.pos.X + 1) * 0.5 * float64(size),
			(1 - (p.pos.Y+1)*0.5) * float64(size),
			p.pos.Z
	}
	ax, ay, az := toScreen(a)
	bx, by, bz := toScreen(b)
	cx, cy, cz := toScreen(cc)

	minX := int(math.Floor(math.Min(math.Min(ax, bx), cx)))
	maxX := int(math.Ceil(math.Max(math.Max(ax, bx), cx)))
	minY := int(math.Floor(math.Min(math.Min(ay, by), cy)))
	maxY := int(math.Ceil(math.Max(math.Max(ay, by), cy)))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= size {
		maxX = size - 1
	}
	if maxY >= size {
		maxY = size - 1
	}

	area := (bx-ax)*(cy-ay) - (by-ay)*(cx-ax)
	if math.Abs(area) < 1e-9 {
		return
	}

	// Slope-scaled bias: grazing triangles push the surface away from the light.
	cosAngle := math.Abs(normal.Dot(lightForward(c)))
	slopeFactor := 1 / math.Max(cosAngle, 0.15)
	bias := (c.TexelWorld*0.8/c.DepthWorld)*slopeFactor + 0.00005

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			w0 := ((bx-px)*(cy-py) - (by-py)*(cx-px)) / area
			w1 := ((cx-px)*(ay-py) - (cy-py)*(ax-px)) / area
			w2 := 1 - w0 - w1
			if w0 < -0.001 || w1 < -0.001 || w2 < -0.001 {
				continue
			}
			z := az*w0 + bz*w1 + cz*w2 - bias
			idx := sm.idx(x, y)
			if z < sm.Depth[idx] {
				sm.Depth[idx] = z
			}
		}
	}
}

// lightForward reconstructs the light direction the cascade view was built from.
func lightForward(c *Cascade) Vec3 {
	// View matrix rows give the camera axes; forward = -third row (world space).
	return Vec3{-c.View.At(2, 0), -c.View.At(2, 1), -c.View.At(2, 2)}.Normalize()
}
