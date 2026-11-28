package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

const (
	FrameWidth  = 1040
	FrameHeight = 740
	SliceX      = 38
	SliceY      = 92
	SliceSize   = 600
	PanelX      = 678
	PanelWidth  = 326
)

type FrameInfo struct {
	Number  int
	Total   int
	State   string
	Caption string
	Camera  Camera
	Report  StreamReport
	Session float64
	Moved   bool
}

type RenderStats struct {
	Fallback int
	Samples  int
}

func (r RenderStats) FallbackRate() float64 {
	if r.Samples == 0 {
		return 0
	}
	return float64(r.Fallback) / float64(r.Samples)
}

func RenderFrame(stream *ChunkStream, info FrameInfo) (*image.RGBA, RenderStats) {
	canvas := image.NewRGBA(image.Rect(0, 0, FrameWidth, FrameHeight))
	fillBackground(canvas)
	drawHeader(canvas, info)
	slice, stats := renderSlice(stream, info.Camera)
	draw.Draw(canvas, slice.Bounds().Add(image.Pt(SliceX, SliceY)), slice, image.Point{}, draw.Src)
	drawSliceFrame(canvas, info)
	drawPanel(canvas, stream, info, stats)
	return canvas, stats
}

func renderSlice(stream *ChunkStream, cam Camera) (*image.RGBA, RenderStats) {
	const ss = 2
	img := image.NewRGBA(image.Rect(0, 0, SliceSize, SliceSize))
	stats := RenderStats{}
	inv := 1.0 / float64(ss*SliceSize)
	for py := 0; py < SliceSize; py++ {
		for px := 0; px < SliceSize; px++ {
			var rr, gg, bb float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (2*float64(px*ss+sx)+1)*inv - 1
					v := 1 - (2*float64(py*ss+sy)+1)*inv
					p := cam.Point(u, v)
					value, level := stream.Sample(p)
					if level < 0 {
						c := backgroundAt(SliceX+px, SliceY+py)
						rr += float64(c.R)
						gg += float64(c.G)
						bb += float64(c.B)
						continue
					}
					stats.Samples++
					if level > 0 {
						stats.Fallback++
					}
					c := shadeVoxel(stream, p, value, level, px, py)
					rr += float64(c.R)
					gg += float64(c.G)
					bb += float64(c.B)
				}
			}
			n := float64(ss * ss)
			img.SetRGBA(px, py, color.RGBA{
				R: uint8(rr / n),
				G: uint8(gg / n),
				B: uint8(bb / n),
				A: 255,
			})
		}
	}
	return img, stats
}

func shadeVoxel(stream *ChunkStream, p Vec3, value float64, level, px, py int) color.RGBA {
	bg := backgroundAt(SliceX+px, SliceY+py)
	if value < 0.022 {
		return bg
	}
	eps := 0.75 / float64(int(BaseDim)>>uint(max(level, 0)))
	vx, _ := stream.Sample(p.Add(Vec3{eps, 0, 0}))
	vy, _ := stream.Sample(p.Add(Vec3{0, eps, 0}))
	vz, _ := stream.Sample(p.Add(Vec3{0, 0, eps}))
	grad := Vec3{-(vx - value) / eps, -(vy - value) / eps, -(vz - value) / eps}
	mag := math.Sqrt(grad.Dot(grad))
	normal := grad.Normalize()
	light := Vec3{-0.38, -0.55, 0.74}.Normalize()
	diff := math.Max(0, normal.Dot(light))
	spec := math.Pow(diff, 18) * 0.20
	ambient := 0.78
	if level > 0 {
		ambient = 0.86
		spec *= 0.35
	}

	c := palette(value)
	lum := ambient + (1.05-ambient)*diff
	edge := clamp01(mag * 0.055)
	r := float64(c.R)*lum + spec*255 + edge*22
	g := float64(c.G)*lum + spec*248 + edge*20
	b := float64(c.B)*lum + spec*226 + edge*18
	if level > 0 && level < MaxLevel {
		r *= 0.995
		g *= 0.998
		b *= 1.006
	}
	grain := math.Sin(float64(px*17+py*31))*0.5 + 0.5
	r += (grain - 0.5) * 2.0
	g += (grain - 0.5) * 2.0
	b += (grain - 0.5) * 2.0
	return color.RGBA{uint8(clamp01(r/255) * 255), uint8(clamp01(g/255) * 255), uint8(clamp01(b/255) * 255), 255}
}

func palette(v float64) color.RGBA {
	type stop struct {
		v float64
		c color.RGBA
	}
	stops := [...]stop{
		{0.00, color.RGBA{5, 8, 12, 255}},
		{0.05, color.RGBA{15, 24, 31, 255}},
		{0.14, color.RGBA{31, 48, 55, 255}},
		{0.25, color.RGBA{74, 91, 91, 255}},
		{0.38, color.RGBA{132, 140, 127, 255}},
		{0.52, color.RGBA{181, 169, 145, 255}},
		{0.68, color.RGBA{224, 211, 184, 255}},
		{0.84, color.RGBA{245, 239, 216, 255}},
		{1.00, color.RGBA{255, 252, 238, 255}},
	}
	v = clamp01(v)
	for i := 1; i < len(stops); i++ {
		if v <= stops[i].v {
			t := (v - stops[i-1].v) / (stops[i].v - stops[i-1].v)
			return color.RGBA{
				uint8(mix(float64(stops[i-1].c.R), float64(stops[i].c.R), t)),
				uint8(mix(float64(stops[i-1].c.G), float64(stops[i].c.G), t)),
				uint8(mix(float64(stops[i-1].c.B), float64(stops[i].c.B), t)),
				255,
			}
		}
	}
	return stops[len(stops)-1].c
}

func fillBackground(dst *image.RGBA) {
	for y := 0; y < FrameHeight; y++ {
		for x := 0; x < FrameWidth; x++ {
			dst.SetRGBA(x, y, backgroundAt(x, y))
		}
	}
}

func backgroundAt(x, y int) color.RGBA {
	dx := (float64(x) - FrameWidth*0.48) / FrameWidth
	dy := (float64(y) - FrameHeight*0.50) / FrameHeight
	rad := math.Sqrt(dx*dx + dy*dy)
	glow := math.Max(0, 1-rad*1.8)
	scan := 0.0
	if y%4 == 0 {
		scan = 1
	}
	r := 5 + 7*glow + scan
	g := 10 + 13*glow + scan
	b := 17 + 18*glow + scan*2
	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}
