// Package noise implements deterministic, allocation-free lattice value noise
// in world coordinates. Because sampling only depends on world position, the
// same value is returned on both sides of a UV seam.
package noise

import (
	"math"

	"weathering/internal/math32"
)

func mathFloor(x float32) float32 { return float32(math.Floor(float64(x))) }

// hash01 returns a deterministic pseudo random value in [0,1) for a lattice
// cell. The constants are the 32-bit splitmix finalizer steps.
func hash01(x, y, z int64, seed int64) float32 {
	var h uint64 = uint64(x)*73856093 ^
		uint64(y)*19349663 ^
		uint64(z)*83492791 ^
		uint64(seed)*2654435761
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float32(h&0xffffff) / float32(1<<24)
}

func smooth(t float32) float32 { return t * t * (3 - 2*t) }

func lerp(a, b, t float32) float32 { return a + (b-a)*t }

// Value3D returns trilinearly interpolated value noise in roughly [0,1].
// frequency is the number of lattice cells per world unit.
func Value3D(p math32.Vec3, frequency, seed float32) float32 {
	q := math32.Scale(p, frequency)
	x0 := int64(mathFloor(q.X))
	y0 := int64(mathFloor(q.Y))
	z0 := int64(mathFloor(q.Z))
	fx := smooth(q.X - float32(x0))
	fy := smooth(q.Y - float32(y0))
	fz := smooth(q.Z - float32(z0))
	s := int64(seed)

	c000 := hash01(x0, y0, z0, s)
	c100 := hash01(x0+1, y0, z0, s)
	c010 := hash01(x0, y0+1, z0, s)
	c110 := hash01(x0+1, y0+1, z0, s)
	c001 := hash01(x0, y0, z0+1, s)
	c101 := hash01(x0+1, y0, z0+1, s)
	c011 := hash01(x0, y0+1, z0+1, s)
	c111 := hash01(x0+1, y0+1, z0+1, s)

	x00 := lerp(c000, c100, fx)
	x10 := lerp(c010, c110, fx)
	x01 := lerp(c001, c101, fx)
	x11 := lerp(c011, c111, fx)
	y0v := lerp(x00, x10, fy)
	y1v := lerp(x01, x11, fy)
	return lerp(y0v, y1v, fz)
}

// Fbm sums octaves of value noise. anisotropy lets callers stretch the
// lattice differently per axis (used for vertical rain streaks): scales below
// one elongate features along that axis.
func Fbm(p math32.Vec3, baseFrequency float32, octaves int, seed float32,
	anisotropy math32.Vec3) float32 {
	scaled := math32.Vec3{
		X: p.X * anisotropy.X,
		Y: p.Y * anisotropy.Y,
		Z: p.Z * anisotropy.Z,
	}
	var sum, amp, norm float32
	freq := baseFrequency
	amp = 1
	for o := 0; o < octaves; o++ {
		sum += Value3D(scaled, freq, seed+float32(o*101)) * amp
		norm += amp
		amp *= 0.5
		freq *= 2
	}
	return sum / norm
}
