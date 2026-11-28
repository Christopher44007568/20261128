package rock

import (
	"math"

	"rocklod/internal/geom"
)

type Prototype struct {
	Name      string
	Seed      uint64
	Scale     geom.Vec3
	Roughness float64
	FloorY    float64
}

func DefaultPrototype(seed uint64) Prototype {
	return Prototype{
		Name:      "weathered granite erratic",
		Seed:      seed,
		Scale:     geom.V3(1.18, 0.92, 1.06),
		Roughness: 0.19,
		FloorY:    -0.64,
	}
}

func (p Prototype) Point(dir geom.Vec3) geom.Vec3 {
	d := dir.Normalize()
	q := d.Mul(2.15).Add(geom.V3(8.3, 2.7, 5.1))
	base := fbm(q, p.Seed) - 0.5
	detail := fbm(q.Mul(2.65).Add(geom.V3(1.7, 9.2, 4.4)), p.Seed^0x9e3779b97f4a7c15) - 0.5
	ridge := 1 - math.Abs(2*fbm(q.Mul(1.25).Add(geom.V3(13.1, 3.8, 7.7)), p.Seed^0xd1b54a32d192ed03)-1)

	radius := 1.0 + p.Roughness*2*base + 0.055*2*detail + 0.035*(ridge-0.5)
	x := d.X * radius * p.Scale.X
	y := d.Y * radius * p.Scale.Y
	z := d.Z * radius * p.Scale.Z

	if y < p.FloorY {
		y = p.FloorY + (y-p.FloorY)*0.045
	}
	return geom.V3(x, y, z)
}

func (p Prototype) Extent() float64 {
	return math.Max(p.Scale.X, math.Max(p.Scale.Y, p.Scale.Z)) * 1.28
}

func fbm(p geom.Vec3, seed uint64) float64 {
	value := 0.0
	amplitude := 0.56
	frequency := 1.0
	norm := 0.0
	for octave := 0; octave < 4; octave++ {
		value += amplitude * valueNoise(p.Mul(frequency), seed+uint64(octave)*0x1000193)
		norm += amplitude
		amplitude *= 0.5
		frequency *= 2.03
	}
	return value / norm
}

func valueNoise(p geom.Vec3, seed uint64) float64 {
	x0, y0, z0 := math.Floor(p.X), math.Floor(p.Y), math.Floor(p.Z)
	fx, fy, fz := smooth(p.X-x0), smooth(p.Y-y0), smooth(p.Z-z0)
	x, y, z := int64(x0), int64(y0), int64(z0)

	c000 := hash3(x, y, z, seed)
	c100 := hash3(x+1, y, z, seed)
	c010 := hash3(x, y+1, z, seed)
	c110 := hash3(x+1, y+1, z, seed)
	c001 := hash3(x, y, z+1, seed)
	c101 := hash3(x+1, y, z+1, seed)
	c011 := hash3(x, y+1, z+1, seed)
	c111 := hash3(x+1, y+1, z+1, seed)

	x00 := geom.Mix(c000, c100, fx)
	x10 := geom.Mix(c010, c110, fx)
	x01 := geom.Mix(c001, c101, fx)
	x11 := geom.Mix(c011, c111, fx)
	y0v := geom.Mix(x00, x10, fy)
	y1v := geom.Mix(x01, x11, fy)
	return geom.Mix(y0v, y1v, fz)
}

func smooth(t float64) float64 {
	return t * t * (3 - 2*t)
}

func hash3(x, y, z int64, seed uint64) float64 {
	h := seed
	h ^= uint64(x) * 0x9e3779b97f4a7c15
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h ^= uint64(y) * 0x94d049bb133111eb
	h = (h ^ (h >> 27)) * 0x94d049bb133111eb
	h ^= uint64(z) * 0xd6e8feb86659fd93
	h = (h ^ (h >> 31)) * 0xd6e8feb86659fd93
	h ^= h >> 32
	return float64(h&((1<<53)-1)) / float64(1<<53)
}
