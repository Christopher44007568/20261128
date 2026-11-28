package vtex

import (
	"image/color"
	"math"
)

type PageImage struct {
	Key   Key
	Size  int
	Width int
	Pix   []color.RGBA
}

type TextureRenderer struct {
	tex   Texture
	pages map[Key]*PageImage
}

func NewTextureRenderer(tex Texture) *TextureRenderer {
	return &TextureRenderer{tex: tex, pages: make(map[Key]*PageImage)}
}

func (r *TextureRenderer) Page(key Key) *PageImage {
	if page, ok := r.pages[key]; ok {
		return page
	}
	nx, _, ok := r.tex.PagesAt(key.Mip)
	if !ok || key.X < 0 || key.X >= nx {
		return nil
	}
	padded := r.tex.PageSize + 2
	page := &PageImage{
		Key:   key,
		Size:  r.tex.PageSize,
		Width: padded,
		Pix:   make([]color.RGBA, padded*padded),
	}
	_, ny, _ := r.tex.PagesAt(key.Mip)
	for py := 0; py < padded; py++ {
		for px := 0; px < padded; px++ {
			u := (float64(key.X) + float64(px-1)/float64(page.Size)) / float64(nx)
			v := (float64(key.Y) + float64(py-1)/float64(page.Size)) / float64(ny)
			page.Pix[py*padded+px] = sampleTerrain(u, v, key.Mip)
		}
	}
	r.pages[key] = page
	return page
}

func (r *TextureRenderer) Sample(key Key, u, v float64) color.RGBA {
	page := r.Page(key)
	if page == nil {
		return color.RGBA{R: 255, G: 0, B: 255, A: 255}
	}
	nx, ny, _ := r.tex.PagesAt(key.Mip)
	localX := u*float64(nx) - float64(key.X)
	localY := v*float64(ny) - float64(key.Y)
	gx := clamp01(localX) * float64(page.Size)
	gy := clamp01(localY) * float64(page.Size)
	x0 := int(math.Floor(gx))
	y0 := int(math.Floor(gy))
	fx := gx - float64(x0)
	fy := gy - float64(y0)
	if x0 >= page.Size {
		x0, fx = page.Size-1, 1
	}
	if y0 >= page.Size {
		y0, fy = page.Size-1, 1
	}
	x1 := minInt(x0+2, page.Width-1)
	y1 := minInt(y0+2, page.Width-1)
	x0++
	y0++
	c00 := page.Pix[y0*page.Width+x0]
	c10 := page.Pix[y0*page.Width+x1]
	c01 := page.Pix[y1*page.Width+x0]
	c11 := page.Pix[y1*page.Width+x1]
	return bilinear(c00, c10, c01, c11, fx, fy)
}

type fRGB struct {
	R, G, B float64
}

func sampleTerrain(u, v float64, mip int) color.RGBA {
	detail := []float64{1, 0.58, 0.30}[mip]
	cx, cy := 0.52, 0.49
	dx := u - cx
	dy := (v - cy) * 1.08
	r := math.Hypot(dx, dy)
	theta := math.Atan2(dy, dx)
	edge := 0.258 + 0.020*math.Sin(5*theta+0.7) +
		0.010*math.Sin(9*theta+1.4) + 0.006*math.Sin(14*theta-0.2)

	wave := fbm(u*17*detail+2.3, v*17*detail-1.7, 4)
	ripple := math.Sin(r*76+wave*7.0) * 0.5
	deep := fRGB{0.025, 0.115, 0.225}
	shallow := fRGB{0.035, 0.470, 0.530}
	lagoon := fRGB{0.160, 0.720, 0.650}
	depth := clamp01((r-edge)/0.32 + 0.30)
	water := mixRGB(shallow, deep, depth)
	if r < edge*1.18 {
		water = mixRGB(lagoon, shallow, clamp01((r-edge*0.96)/0.22))
	}
	water = mixRGB(water, fRGB{0.60, 0.90, 0.86}, math.Max(0, ripple)*0.035*detail)

	if r > edge*1.015 {
		water = addLight(water, 0.025)
		return toRGBA(water)
	}

	sand := fRGB{0.850, 0.735, 0.475}
	grass := fRGB{0.180, 0.455, 0.235}
	darkGrass := fRGB{0.075, 0.250, 0.150}
	rock := fRGB{0.365, 0.345, 0.300}
	snow := fRGB{0.860, 0.865, 0.815}

	coast := clamp01((r - edge*0.78) / (edge * 0.24))
	land := mixRGB(grass, sand, coast*coast)
	vegetation := fbm(u*29*detail-4.0, v*29*detail+3.0, 4)
	land = mixRGB(land, darkGrass, clamp01((vegetation-0.48)*1.7)*0.55)

	mountain := math.Exp(-math.Pow((u-0.505)/0.070, 2) -
		math.Pow((v-0.445)/0.082, 2))
	ridge := math.Exp(-math.Pow((u+0.25*v-0.66)/0.045, 2)) * 0.45
	height := clamp01((mountain + ridge) * (0.72 + 0.28*vegetation))
	if height > 0.24 {
		rockMix := clamp01((height - 0.24) / 0.48)
		land = mixRGB(land, rock, rockMix*0.90)
		land = addLight(land, (height-0.45)*0.16)
		if height > 0.78 {
			land = mixRGB(land, snow, clamp01((height-0.78)/0.16)*0.85)
		}
	}

	path := math.Abs(math.Sin(u*12+v*4+1.2)) * 0.012
	pathCenter := 0.16 + 0.05*math.Sin(v*11)
	if height < 0.28 && math.Abs((1-u)-pathCenter) < path && coast < 0.55 {
		land = mixRGB(land, sand, 0.52)
	}

	foam := clamp01((edge-r)/0.012) * clamp01((r-edge*0.91)/0.02)
	land = mixRGB(land, fRGB{0.92, 0.97, 0.90}, foam*0.55)
	return toRGBA(land)
}

func bilinear(c00, c10, c01, c11 color.RGBA, fx, fy float64) color.RGBA {
	return color.RGBA{
		R: uint8(lerp(lerp(float64(c00.R), float64(c10.R), fx),
			lerp(float64(c01.R), float64(c11.R), fx), fy)),
		G: uint8(lerp(lerp(float64(c00.G), float64(c10.G), fx),
			lerp(float64(c01.G), float64(c11.G), fx), fy)),
		B: uint8(lerp(lerp(float64(c00.B), float64(c10.B), fx),
			lerp(float64(c01.B), float64(c11.B), fx), fy)),
		A: 255,
	}
}

func hash2(x, y int) float64 {
	n := uint32(x)*0x1f123bb5 + uint32(y)*0x5f356495
	n ^= n >> 15
	n *= 0x2c1b3c6d
	n ^= n >> 12
	n *= 0x297a2d39
	n ^= n >> 15
	return float64(n&0x00ffffff) / float64(0x00ffffff)
}

func valueNoise(x, y float64) float64 {
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	fx = fx * fx * (3 - 2*fx)
	fy = fy * fy * (3 - 2*fy)
	a := hash2(x0, y0)
	b := hash2(x0+1, y0)
	c := hash2(x0, y0+1)
	d := hash2(x0+1, y0+1)
	return lerp(lerp(a, b, fx), lerp(c, d, fx), fy)
}

func fbm(x, y float64, octaves int) float64 {
	sum, amp, norm := 0.0, 1.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += valueNoise(x, y) * amp
		norm += amp
		x = x*2.03 + 11.7
		y = y*2.01 - 7.3
		amp *= 0.52
	}
	return sum / norm
}

func mixRGB(a, b fRGB, t float64) fRGB {
	t = clamp01(t)
	return fRGB{lerp(a.R, b.R, t), lerp(a.G, b.G, t), lerp(a.B, b.B, t)}
}

func addLight(c fRGB, amount float64) fRGB {
	return fRGB{clamp01(c.R + amount), clamp01(c.G + amount), clamp01(c.B + amount)}
}

func toRGBA(c fRGB) color.RGBA {
	return color.RGBA{
		R: uint8(clamp01(c.R)*255 + 0.5),
		G: uint8(clamp01(c.G)*255 + 0.5),
		B: uint8(clamp01(c.B)*255 + 0.5),
		A: 255,
	}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
