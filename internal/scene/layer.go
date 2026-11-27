package scene

import (
	"math"

	"halfres-upscale/upscale"
)

type mask struct {
	width  int
	height int
	cover  []float64
}

func newMask(width, height int) *mask {
	return &mask{width: width, height: height, cover: make([]float64, width*height)}
}

func (m *mask) coverAt(x, y int) float64 {
	return m.cover[y*m.width+x]
}

func (m *mask) keepMax(x, y int, value float64) {
	i := y*m.width + x
	if value > m.cover[i] {
		m.cover[i] = value
	}
}

func (m *mask) stroke(x0, y0, x1, y1, radius float64) {
	minX := maxInt(0, int(math.Floor(math.Min(x0, x1)-radius-1)))
	maxX := minInt(m.width-1, int(math.Ceil(math.Max(x0, x1)+radius+1)))
	minY := maxInt(0, int(math.Floor(math.Min(y0, y1)-radius-1)))
	maxY := minInt(m.height-1, int(math.Ceil(math.Max(y0, y1)+radius+1)))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			d := segmentDistance(float64(x)+0.5, float64(y)+0.5, x0, y0, x1, y1)
			cov := clamp(radius+0.5-d, 0, 1)
			m.keepMax(x, y, cov)
		}
	}
}

func (m *mask) roundedBox(cx, cy, halfW, halfH, radius, angle float64) {
	minX := maxInt(0, int(math.Floor(cx-halfW-halfH-2)))
	maxX := minInt(m.width-1, int(math.Ceil(cx+halfW+halfH+2)))
	minY := maxInt(0, int(math.Floor(cy-halfW-halfH-2)))
	maxY := minInt(m.height-1, int(math.Ceil(cy+halfW+halfH+2)))
	sinA, cosA := math.Sincos(angle)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5 - cx
			py := float64(y) + 0.5 - cy
			rx := px*cosA + py*sinA
			ry := -px*sinA + py*cosA
			d := roundedBoxSDF(rx, ry, halfW, halfH, radius)
			m.keepMax(x, y, clamp(0.5-d, 0, 1))
		}
	}
}

func (m *mask) circle(cx, cy, radius float64) {
	minX := maxInt(0, int(math.Floor(cx-radius-1)))
	maxX := minInt(m.width-1, int(math.Ceil(cx+radius+1)))
	minY := maxInt(0, int(math.Floor(cy-radius-1)))
	maxY := minInt(m.height-1, int(math.Ceil(cy+radius+1)))
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			d := math.Hypot(dx, dy) - radius
			m.keepMax(x, y, clamp(0.5-d, 0, 1))
		}
	}
}

func composite(f *upscale.Frame, m *mask, paint func(x, y int) upscale.Color, opacity, depth, depthThreshold float64) {
	for y := 0; y < f.Height; y++ {
		for x := 0; x < f.Width; x++ {
			cov := m.coverAt(x, y)
			if cov <= 0 {
				continue
			}
			src := paint(x, y)
			a := clamp(src.A*opacity*cov, 0, 1)
			if a <= 1e-8 {
				continue
			}
			i := f.Index(x, y)
			dst := f.Pixels[i]
			outA := a + dst.A*(1-a)
			if outA <= 1e-12 {
				continue
			}
			pr := src.R*a + dst.R*dst.A*(1-a)
			pg := src.G*a + dst.G*dst.A*(1-a)
			pb := src.B*a + dst.B*dst.A*(1-a)
			f.Pixels[i] = upscale.Color{
				R: clamp(pr/outA, 0, 1),
				G: clamp(pg/outA, 0, 1),
				B: clamp(pb/outA, 0, 1),
				A: clamp(outA, 0, 1),
			}
			if cov >= depthThreshold {
				f.Depth[i] = depth
			}
		}
	}
}

func segmentDistance(px, py, x0, y0, x1, y1 float64) float64 {
	dx := x1 - x0
	dy := y1 - y0
	if dx == 0 && dy == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / (dx*dx + dy*dy)
	t = clamp(t, 0, 1)
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}

func roundedBoxSDF(px, py, halfW, halfH, radius float64) float64 {
	qx := math.Abs(px) - halfW + radius
	qy := math.Abs(py) - halfH + radius
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - radius
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
