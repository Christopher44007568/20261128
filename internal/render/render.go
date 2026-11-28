// Package render draws PNG maps of the scatter result using only the
// standard library: a colored distribution map, a model-instance map and
// a floating-root error map.
package render

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"vegscatter/internal/scatter"
)

// Map ties a scatterer to a pixel image of the [0,size] world square.
type Map struct {
	S    *scatter.Scatterer
	Size float64
	Px   int
}

// NewMap builds a renderer for a size x size world at px pixels per side.
func NewMap(s *scatter.Scatterer, size float64, px int) *Map {
	return &Map{S: s, Size: size, Px: px}
}

func (m *Map) toWorld(px, py int) (float64, float64) {
	return (float64(px) + 0.5) * m.Size / float64(m.Px),
		(float64(py) + 0.5) * m.Size / float64(m.Px)
}

func (m *Map) toPixel(x, y float64) (int, int) {
	return int(x * float64(m.Px) / m.Size), int(y * float64(m.Px) / m.Size)
}

// terrainBase colors the ground: water blue, else a height-shaded
// green-to-rock gradient with slope darkening.
func (m *Map) terrainBase(x, y float64) color.RGBA {
	t := m.S.Ter
	h := t.Height(x, y)
	if h < t.WaterLevel {
		depth := math.Min(1, (t.WaterLevel-h)/6)
		return color.RGBA{uint8(40 - 20*depth), uint8(90 - 40*depth), uint8(160 - 60*depth), 255}
	}
	f := math.Min(1, math.Max(0, (h-t.WaterLevel)/(m.S.Params.TreeLine-t.WaterLevel)))
	r := 60 + 140*f
	g := 120 + 60*(1-f)
	b := 60 + 40*f
	// darken steep slopes toward rock gray
	sl := math.Min(1, t.Slope(x, y)/m.S.Params.MaxSlope)
	r = r*(1-0.5*sl) + 110*0.5*sl
	g = g*(1-0.5*sl) + 105*0.5*sl
	b = b*(1-0.5*sl) + 100*0.5*sl
	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}

func blend(dst, src color.RGBA, a float64) color.RGBA {
	return color.RGBA{
		uint8(float64(dst.R)*(1-a) + float64(src.R)*a),
		uint8(float64(dst.G)*(1-a) + float64(src.G)*a),
		uint8(float64(dst.B)*(1-a) + float64(src.B)*a),
		255,
	}
}

func fillCircle(img *image.RGBA, cx, cy, rad int, c color.RGBA) {
	for y := cy - rad; y <= cy+rad; y++ {
		for x := cx - rad; x <= cx+rad; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= rad*rad {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func ringCircle(img *image.RGBA, cx, cy, rad int, c color.RGBA) {
	for a := 0.0; a < 2*math.Pi; a += 0.02 {
		x := cx + int(math.Cos(a)*float64(rad))
		y := cy + int(math.Sin(a)*float64(rad))
		if x >= 0 && y >= 0 && x < img.Bounds().Dx() && y < img.Bounds().Dy() {
			img.SetRGBA(x, y, c)
		}
	}
}

func save(img *image.RGBA, dir, name string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return "", err
	}
	return p, nil
}

var speciesColor = map[scatter.Species]color.RGBA{
	scatter.Shrub: {R: 0x6b, G: 0xa3, B: 0x3a, A: 255},
	scatter.Oak:   {R: 0x1d, G: 0x6f, B: 0x2e, A: 255},
	scatter.Pine:  {R: 0x0b, G: 0x45, B: 0x33, A: 255},
}

// Distribution renders the colored density map: terrain base, road
// overlay, density weight as a warm tint and vegetation dots on top.
func (m *Map) Distribution(insts []scatter.Instance, dir, name string) (string, error) {
	img := image.NewRGBA(image.Rect(0, 0, m.Px, m.Px))
	for py := 0; py < m.Px; py++ {
		for px := 0; px < m.Px; px++ {
			x, y := m.toWorld(px, py)
			c := m.terrainBase(x, y)
			if m.S.Road.OnRoad(x, y) {
				c = color.RGBA{0x4a, 0x4a, 0x4e, 255}
			} else if w := m.S.Weight(x, y); w > 0 {
				c = blend(c, color.RGBA{0xff, 0xd1, 0x54, 255}, 0.35*w)
			}
			img.SetRGBA(px, py, c)
		}
	}
	for _, in := range insts {
		px, py := m.toPixel(in.X, in.Y)
		fillCircle(img, px, py, 1, color.RGBA{0x08, 0x38, 0x10, 255})
	}
	return save(img, dir, name)
}

// Instances renders the model-instance map: each vegetation instance as a
// species-colored canopy disc with a trunk dot, over a light terrain base.
func (m *Map) Instances(insts []scatter.Instance, dir, name string) (string, error) {
	img := image.NewRGBA(image.Rect(0, 0, m.Px, m.Px))
	for py := 0; py < m.Px; py++ {
		for px := 0; px < m.Px; px++ {
			x, y := m.toWorld(px, py)
			c := m.terrainBase(x, y)
			img.SetRGBA(px, py, blend(c, color.RGBA{0xf2, 0xef, 0xe6, 255}, 0.72))
		}
	}
	for _, in := range insts {
		px, py := m.toPixel(in.X, in.Y)
		rad := 2 + int(in.Scale*2)
		fillCircle(img, px, py, rad, speciesColor[in.Species])
		fillCircle(img, px, py, 1, color.RGBA{0x4a, 0x2f, 0x16, 255})
	}
	return save(img, dir, name)
}

// RootErrors renders the floating-root error map: healthy instances in
// muted green, floating-root instances as red rings with a cross marker.
func (m *Map) RootErrors(insts []scatter.Instance, dir, name string) (string, int, error) {
	img := image.NewRGBA(image.Rect(0, 0, m.Px, m.Px))
	for py := 0; py < m.Px; py++ {
		for px := 0; px < m.Px; px++ {
			x, y := m.toWorld(px, py)
			img.SetRGBA(px, py, m.terrainBase(x, y))
		}
	}
	bad := 0
	for _, in := range insts {
		px, py := m.toPixel(in.X, in.Y)
		if !in.FloatingRoot {
			fillCircle(img, px, py, 1, color.RGBA{0x2c, 0x7a, 0x38, 255})
			continue
		}
		bad++
		red := color.RGBA{0xe8, 0x1a, 0x1a, 255}
		ringCircle(img, px, py, 4, red)
		for d := -3; d <= 3; d++ {
			if px+d >= 0 && px+d < m.Px {
				img.SetRGBA(px+d, py, red)
			}
			if py+d >= 0 && py+d < m.Px {
				img.SetRGBA(px, py+d, red)
			}
		}
	}
	p, err := save(img, dir, name)
	return p, bad, err
}

// Summary formats per-render statistics for the CLI.
func Summary(insts []scatter.Instance) string {
	var shrub, oak, pine, bad int
	for _, in := range insts {
		switch in.Species {
		case scatter.Shrub:
			shrub++
		case scatter.Oak:
			oak++
		case scatter.Pine:
			pine++
		}
		if in.FloatingRoot {
			bad++
		}
	}
	return fmt.Sprintf("instances=%d shrub=%d oak=%d pine=%d floatingRoots=%d",
		len(insts), shrub, oak, pine, bad)
}
