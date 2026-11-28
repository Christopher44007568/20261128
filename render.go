package main

import "math"

// Hit records the closest ray-scene intersection for one pixel.
type Hit struct {
	T      float64
	Point  Vec3
	Normal Vec3
	Color  Vec3
}

const rayEps = 1e-4

func rayTri(origin, dir Vec3, t Tri) (float64, bool) {
	e1 := t.V[1].Sub(t.V[0])
	e2 := t.V[2].Sub(t.V[0])
	p := dir.Cross(e2)
	det := e1.Dot(p)
	if math.Abs(det) < 1e-10 {
		return 0, false
	}
	invDet := 1 / det
	s := origin.Sub(t.V[0])
	u := s.Dot(p) * invDet
	if u < -rayEps || u > 1+rayEps {
		return 0, false
	}
	q := s.Cross(e1)
	v := dir.Dot(q) * invDet
	if v < -rayEps || u+v > 1+rayEps {
		return 0, false
	}
	tt := e2.Dot(q) * invDet
	if tt < rayEps {
		return 0, false
	}
	return tt, true
}

func castRay(origin, dir Vec3, tris []Tri) (Hit, bool) {
	best := Hit{T: math.Inf(1)}
	found := false
	for _, t := range tris {
		tt, ok := rayTri(origin, dir, t)
		if ok && tt < best.T {
			best.T = tt
			best.Point = origin.Add(dir.Scale(tt))
			best.Normal = t.N
			best.Color = t.Color
			found = true
		}
	}
	return best, found
}

func cameraRay(cam Camera, px, py, w, h int) (origin, dir Vec3) {
	f, right, up := cam.basis()
	tanHalf := math.Tan(cam.Fovy / 2)
	ndcX := (float64(px)+0.5)/float64(w)*2 - 1
	ndcY := 1 - ((float64(py)+0.5)/float64(h))*2
	dir = f.Add(right.Scale(ndcX * tanHalf * cam.Aspect)).
		Add(up.Scale(ndcY * tanHalf)).Normalize()
	return cam.Eye, dir
}

// shadowVisibility samples one cascade with a fixed PCF kernel whose world
// radius is supplied by the caller so softness stays continuous.
func shadowVisibility(c *Cascade, worldPos, normal Vec3, worldRadius float64) (float64, int) {
	// Normal-offset bias pushes the receiver along its own normal, the robust
	// cure for grazing-angle acne under a low sun without detaching shadows.
	offsetPos := worldPos.Add(normal.Scale(c.TexelWorld * 3.0))
	center := c.Vp.transformPoint(offsetPos)
	if center.X < -1 || center.X > 1 || center.Y < -1 || center.Y > 1 {
		return 1, c.Index
	}
	uv := (center.X + 1) * 0.5
	vv := (center.Y + 1) * 0.5
	// Convert the world radius into a texel span so the disk actually covers
	// the requested number of shadow-map texels.
	radiusTexels := worldRadius / c.TexelWorld
	uvPerTexel := 1 / float64(c.ShadowMap.Size)

	// 12-tap Poisson disk, coordinates normalized to roughly the unit radius.
	poisson := [12][2]float64{
		{-0.65, -0.65}, {0.65, -0.65}, {-0.65, 0.65}, {0.65, 0.65},
		{0.0, -0.95}, {0.95, 0.0}, {0.0, 0.95}, {-0.95, 0.0},
		{-0.35, -0.15}, {0.30, -0.35}, {0.20, 0.45}, {-0.45, 0.25},
	}
	shadowed, total := 0.0, 0.0
	// Rotate the disk per pixel using a hash so quantization never aligns into
	// visible stripes along the light direction.
	angle := hash2(worldPos.X, worldPos.Z) * 2 * math.Pi
	cosA, sinA := math.Cos(angle), math.Sin(angle)
	for _, tap := range poisson {
		rx := tap[0]*cosA - tap[1]*sinA
		ry := tap[0]*sinA + tap[1]*cosA
		u := uv + rx*radiusTexels*uvPerTexel
		v := vv + ry*radiusTexels*uvPerTexel
		{
			d, inside := c.ShadowMap.sample(u, v)
			total++
			if inside && center.Z-c.normalBias() > d {
				shadowed++
			}
		}
	}
	return 1 - shadowed/total, c.Index
}

func hash2(x, y float64) float64 {
	s := math.Sin(x*127.1+y*311.7) * 43758.5453
	return s - math.Floor(s)
}

// selectCascade returns the first cascade whose far plane covers the distance.
func selectCascade(cascades []*Cascade, dist float64) int {
	for i, c := range cascades {
		if dist <= c.SplitFar {
			return i
		}
	}
	return len(cascades) - 1
}

// RenderFrame shades the scene from the camera and returns an RGBA image buffer.
func RenderFrame(cam Camera, lightDir Vec3, cascades []*Cascade, tris []Tri, w, h int) *FrameBuffer {
	fb := NewFrameBuffer(w, h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			origin, dir := cameraRay(cam, x, y, w, h)
			hit, ok := castRay(origin, dir, tris)
			if !ok {
				fb.set(x, y, Vec3{0.10, 0.12, 0.16})
				continue
			}
			dist := hit.Point.Sub(cam.Eye).Len()
			idx := selectCascade(cascades, dist)

			// Ambient plus lambert direct term.
			diff := math.Max(hit.Normal.Dot(lightDir.Scale(-1)), 0)
			base := hit.Color.Scale(0.22 + 0.78*diff)

			vis, _ := blendedShadow(cascades, idx, dist, hit.Point, hit.Normal)
			color := base.Scale(0.25 + 0.75*vis)

			// Smooth atmospheric depth cue (kept weak so it cannot band).
			fog := clamp01((dist-cam.Near)/(cam.Far-cam.Near)) * 0.18
			fog = fog * fog * (3 - 2*fog)
			color = color.Scale(1 - fog).Add(Vec3{0.10, 0.12, 0.16}.Scale(fog))
			fb.set(x, y, color)
			fb.Cascade[x+y*w] = byte(idx)
			fb.Depth[x+y*w] = dist
			fb.Vis[x+y*w] = vis
		}
	}
	return fb
}

// blendedShadow combines adjacent cascades inside the overlap band and
// interpolates the world-space PCF radius across the blend, guaranteeing that
// edge softness changes smoothly instead of popping at split boundaries.
func blendedShadow(cascades []*Cascade, idx int, dist float64, p, normal Vec3) (float64, float64) {
	c := cascades[idx]
	radius := c.PCFRadius
	vis, _ := shadowVisibility(c, p, normal, radius)
	if idx == len(cascades)-1 || dist < c.BlendStart {
		return vis, radius
	}
	t := smoothstep((dist - c.BlendStart) / (c.SplitFar - c.BlendStart))
	next := cascades[idx+1]
	nextVis, _ := shadowVisibility(next, p, normal, next.PCFRadius)
	blendedRadius := lerp(radius, next.PCFRadius, t)
	return lerp(vis, nextVis, t), blendedRadius
}
