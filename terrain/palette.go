package terrain

import (
	"image/color"
	"math"
)

type colorStop struct {
	at float64
	c  color.RGBA
}

var terrainStops = []colorStop{
	{0.00, color.RGBA{54, 92, 61, 255}},
	{0.24, color.RGBA{80, 112, 67, 255}},
	{0.44, color.RGBA{116, 128, 78, 255}},
	{0.60, color.RGBA{145, 137, 96, 255}},
	{0.75, color.RGBA{169, 150, 119, 255}},
	{0.89, color.RGBA{202, 190, 172, 255}},
	{1.00, color.RGBA{241, 240, 235, 255}},
}

func terrainPalette(t float64) color.RGBA {
	return sampleStops(terrainStops, clamp01(t))
}

func sampleStops(stops []colorStop, t float64) color.RGBA {
	for i := 1; i < len(stops); i++ {
		if t > stops[i].at {
			continue
		}
		a, b := stops[i-1], stops[i]
		f := (t - a.at) / (b.at - a.at)
		return color.RGBA{
			R: mixChannel(a.c.R, b.c.R, f),
			G: mixChannel(a.c.G, b.c.G, f),
			B: mixChannel(a.c.B, b.c.B, f),
			A: 255,
		}
	}
	return stops[len(stops)-1].c
}

func mixChannel(a, b uint8, t float64) uint8 {
	v := float64(a) + (float64(b)-float64(a))*t
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return uint8(math.Round(v))
}

func dropColor(v float64) color.RGBA {
	if v >= 0 {
		t := math.Pow(v, 0.72)
		return sampleStops([]colorStop{
			{0.00, color.RGBA{248, 244, 228, 255}},
			{0.28, color.RGBA{252, 222, 97, 255}},
			{0.62, color.RGBA{239, 119, 45, 255}},
			{1.00, color.RGBA{156, 9, 30, 255}},
		}, t)
	}
	t := math.Pow(-v, 0.72)
	return sampleStops([]colorStop{
		{0.00, color.RGBA{244, 246, 247, 255}},
		{0.30, color.RGBA{160, 204, 235, 255}},
		{0.65, color.RGBA{47, 112, 189, 255}},
		{1.00, color.RGBA{15, 42, 119, 255}},
	}, t)
}

func mixRGBA(a, b color.RGBA, t float64) color.RGBA {
	t = clamp01(t)
	return color.RGBA{
		R: mixChannel(a.R, b.R, t),
		G: mixChannel(a.G, b.G, t),
		B: mixChannel(a.B, b.B, t),
		A: 255,
	}
}
