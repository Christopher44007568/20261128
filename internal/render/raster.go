package render

import (
	"image/color"
	"math"

	"rocklod/internal/geom"
)

type SceneOptions struct {
	Mesh          *geom.Mesh
	Bounds        geom.Sphere
	Camera        Camera
	Width         int
	Height        int
	Supersample   int
	Light         geom.Vec3
	ShowBounds    bool
	ShowContact   bool
	ShadowEnabled bool
}

type scenePass struct {
	opts   SceneOptions
	w, h   int
	camera Camera
	basis  cameraBasis
	zbuf   []float64
	shadow *shadowMap
	light  geom.Vec3
}

func RenderRock(opts SceneOptions) *Canvas {
	if opts.Supersample < 1 {
		opts.Supersample = 1
	}
	if opts.Light.Len() < 1e-9 {
		opts.Light = geom.V3(-0.38, 0.82, 0.42)
	}
	w, h := opts.Width*opts.Supersample, opts.Height*opts.Supersample
	p := &scenePass{
		opts:   opts,
		w:      w,
		h:      h,
		camera: opts.Camera,
		basis:  opts.Camera.basis(),
		zbuf:   make([]float64, w*h),
		light:  opts.Light.Normalize(),
	}
	for i := range p.zbuf {
		p.zbuf[i] = math.Inf(1)
	}
	if opts.ShadowEnabled {
		p.shadow = buildShadowMap(opts.Mesh, p.light, 640)
	}

	img := NewCanvas(w, h, color.RGBA{R: 14, G: 20, B: 25, A: 255})
	p.drawBackdropAndGround(img)
	p.drawMesh(img)
	if opts.ShowBounds {
		p.drawBounds(img)
	}
	if opts.ShowContact {
		p.drawContact(img)
	}
	p.addVignette(img)
	if opts.Supersample > 1 {
		return Downsample(img, opts.Supersample)
	}
	return img
}

func (p *scenePass) drawBackdropAndGround(img *Canvas) {
	top := color.RGBA{R: 13, G: 19, B: 25, A: 255}
	bottom := color.RGBA{R: 22, G: 29, B: 34, A: 255}
	ground := color.RGBA{R: 36, G: 43, B: 44, A: 255}
	groundLine := color.RGBA{R: 87, G: 101, B: 98, A: 255}
	shadowCol := color.RGBA{R: 13, G: 20, B: 24, A: 255}
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			nx := (float64(x)+0.5)/float64(p.w)*2 - 1
			ny := 1 - (float64(y)+0.5)/float64(p.h)*2
			ray := p.camera.Ray(nx, ny, p.w, p.h)
			if ray.Y >= -1e-5 || p.camera.Eye.Y <= 0 {
				img.Set(x, y, LerpColor(top, bottom, float64(y)/float64(p.h)))
				continue
			}
			t := -p.camera.Eye.Y / ray.Y
			if t <= 0 || t > 80 {
				img.Set(x, y, LerpColor(top, bottom, float64(y)/float64(p.h)))
				continue
			}
			world := p.camera.Eye.Add(ray.Mul(t))
			radial := math.Hypot(world.X, world.Z)
			if radial > 26 {
				img.Set(x, y, LerpColor(top, bottom, float64(y)/float64(p.h)))
				continue
			}
			viewDepth := world.Sub(p.camera.Eye).Dot(p.basis.forward)
			base := ground
			fade := geom.Clamp((radial-5)/16, 0, 0.72)
			base = LerpColor(base, bottom, fade*0.55)
			grid := groundGrid(world.X, world.Z, 0.55)
			base = LerpColor(base, groundLine, grid*0.22)
			if p.shadow != nil {
				s := p.shadow.Sample(world, p.light)
				base = LerpColor(base, shadowCol, s*0.78)
			}
			horizonFade := geom.Clamp((radial-12)/14, 0, 1)
			base = LerpColor(base, LerpColor(top, bottom, float64(y)/float64(p.h)), horizonFade*0.85)
			img.Set(x, y, base)
			p.zbuf[y*p.w+x] = viewDepth
		}
	}
}

func groundGrid(x, z, spacing float64) float64 {
	fx := math.Abs(x/spacing - math.Round(x/spacing))
	fz := math.Abs(z/spacing - math.Round(z/spacing))
	dx := (0.5 - fx) * spacing
	dz := (0.5 - fz) * spacing
	line := math.Exp(-math.Pow(dx/0.012, 2)) + math.Exp(-math.Pow(dz/0.012, 2))
	return geom.Clamp(line, 0, 1)
}

func (p *scenePass) drawMesh(img *Canvas) {
	m := p.opts.Mesh
	projected := make([]geom.Vec2, len(m.Vertices))
	viewZ := make([]float64, len(m.Vertices))
	for i, v := range m.Vertices {
		sp, z, ok := p.camera.Project(v, p.w, p.h)
		projected[i] = sp
		viewZ[i] = z
		if !ok {
			viewZ[i] = -1
		}
	}
	for i := 0; i+2 < len(m.Indices); i += 3 {
		a, b, c := m.Indices[i], m.Indices[i+1], m.Indices[i+2]
		if viewZ[a] <= 0 || viewZ[b] <= 0 || viewZ[c] <= 0 {
			continue
		}
		p.rasterRockTriangle(img, projected, viewZ, m, a, b, c)
	}
}

func (p *scenePass) rasterRockTriangle(img *Canvas, projected []geom.Vec2, viewZ []float64, m *geom.Mesh, ia, ib, ic int) {
	a, b, c := projected[ia], projected[ib], projected[ic]
	denom := (b.Y-c.Y)*(a.X-c.X) + (c.X-b.X)*(a.Y-c.Y)
	if math.Abs(denom) < 1e-9 {
		return
	}
	minX := int(math.Floor(math.Min(a.X, math.Min(b.X, c.X))))
	maxX := int(math.Ceil(math.Max(a.X, math.Max(b.X, c.X))))
	minY := int(math.Floor(math.Min(a.Y, math.Min(b.Y, c.Y))))
	maxY := int(math.Ceil(math.Max(a.Y, math.Max(b.Y, c.Y))))
	minX, maxX = clampInt(minX, 0, p.w-1), clampInt(maxX, 0, p.w-1)
	minY, maxY = clampInt(minY, 0, p.h-1), clampInt(maxY, 0, p.h-1)
	invZa, invZb, invZc := 1/viewZ[ia], 1/viewZ[ib], 1/viewZ[ic]
	wa, wb, wc := m.Vertices[ia], m.Vertices[ib], m.Vertices[ic]
	na, nb, nc := m.Normals[ia], m.Normals[ib], m.Normals[ic]

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			l0 := ((b.Y-c.Y)*(px-c.X) + (c.X-b.X)*(py-c.Y)) / denom
			l1 := ((c.Y-a.Y)*(px-c.X) + (a.X-c.X)*(py-c.Y)) / denom
			l2 := 1 - l0 - l1
			if l0 < -1e-5 || l1 < -1e-5 || l2 < -1e-5 {
				continue
			}
			invZ := l0*invZa + l1*invZb + l2*invZc
			if invZ <= 1e-9 {
				continue
			}
			depth := 1 / invZ
			idx := y*p.w + x
			if depth >= p.zbuf[idx]-1e-4 {
				continue
			}
			pw0, pw1, pw2 := l0*invZa/invZ, l1*invZb/invZ, l2*invZc/invZ
			world := wa.Mul(pw0).Add(wb.Mul(pw1)).Add(wc.Mul(pw2))
			normal := na.Mul(pw0).Add(nb.Mul(pw1)).Add(nc.Mul(pw2)).Normalize()
			col := p.shadeRock(world, normal)
			img.Set(x, y, col)
			p.zbuf[idx] = depth
		}
	}
}

func (p *scenePass) shadeRock(world, normal geom.Vec3) color.RGBA {
	view := p.camera.Eye.Sub(world).Normalize()
	if normal.Dot(view) < 0 {
		normal = normal.Mul(-1)
	}
	diffuse := math.Max(0, normal.Dot(p.light))
	half := p.light.Add(view).Normalize()
	spec := math.Pow(math.Max(0, normal.Dot(half)), 22) * 0.24
	sky := normal.Y*0.5 + 0.5
	ambient := 0.22 + 0.17*sky
	mottle := 0.5 + 0.5*math.Sin(world.X*15.7+world.Y*9.1+world.Z*13.3+math.Sin(world.Z*7.4)*1.8)
	base := color.RGBA{
		R: uint8(108 + 22*mottle),
		G: uint8(105 + 19*mottle),
		B: uint8(91 + 14*mottle),
		A: 255,
	}
	lit := ambient + 0.82*diffuse
	r := float64(base.R)*lit + 48*spec
	g := float64(base.G)*lit + 45*spec
	b := float64(base.B)*lit + 37*spec
	rim := math.Pow(1-math.Max(0, normal.Dot(view)), 3) * 0.12
	r += 24 * rim
	g += 34 * rim
	b += 42 * rim
	return color.RGBA{R: clampByte(r), G: clampByte(g), B: clampByte(b), A: 255}
}

func (p *scenePass) drawBounds(img *Canvas) {
	s := p.opts.Bounds
	rings := [][2]geom.Vec3{
		{geom.V3(1, 0, 0), geom.V3(0, 1, 0)},
		{geom.V3(1, 0, 0), geom.V3(0, 0, 1)},
		{geom.V3(0, 1, 0), geom.V3(0, 0, 1)},
	}
	col := color.RGBA{R: 95, G: 204, B: 221, A: 255}
	for _, ring := range rings {
		prev, prevOK := geom.Vec2{}, false
		for i := 0; i <= 96; i++ {
			t := float64(i) / 96 * math.Pi * 2
			point := s.Center.Add(ring[0].Mul(math.Cos(t) * s.Radius)).Add(ring[1].Mul(math.Sin(t) * s.Radius))
			cur, _, ok := p.camera.Project(point, p.w, p.h)
			if i%6 < 3 && prevOK && ok {
				img.Line(prev.X, prev.Y, cur.X, cur.Y, 0.75*float64(p.opts.Supersample), col, 0.34)
			}
			prev, prevOK = cur, ok
		}
	}
}

func (p *scenePass) drawContact(img *Canvas) {
	point, _, ok := p.camera.Project(geom.V3(0, 0.002, 0), p.w, p.h)
	if !ok {
		return
	}
	col := color.RGBA{R: 225, G: 189, B: 103, A: 255}
	r := 5.0 * float64(p.opts.Supersample)
	img.Circle(point.X, point.Y, r, false, 1.2*float64(p.opts.Supersample), col, 0.9)
	img.Line(point.X-r*1.7, point.Y, point.X+r*1.7, point.Y, 0.8*float64(p.opts.Supersample), col, 0.5)
}

func (p *scenePass) addVignette(img *Canvas) {
	cx, cy := float64(p.w)*0.5, float64(p.h)*0.52
	maxD := math.Hypot(cx, cy)
	for y := 0; y < p.h; y++ {
		for x := 0; x < p.w; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / maxD
			if d > 0.55 {
				img.Blend(x, y, color.RGBA{R: 6, G: 10, B: 13, A: 255}, (d-0.55)*0.42)
			}
		}
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
