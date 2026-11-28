package sim

import (
	"math/rand"

	"frustumdiag/internal/geom"
)

// Object is a scene object identified by a stable ID with an AABB.
type Object struct {
	ID     int
	Name   string
	Box    geom.AABB
	Color  string
	Radius float64 // bounding sphere radius, drives boundary diagnostics
}

// Params controls the deterministic scenario.
type Params struct {
	Frames      int
	GridCols    int
	GridRows    int
	GuardMargin float64
	Aspect      float64
	FOVY        float64
	Near        float64
	Far         float64
}

// DefaultParams returns the scenario used by the CLI.
func DefaultParams() Params {
	return Params{
		Frames:      120,
		GridCols:    96,
		GridRows:    54,
		GuardMargin: 0.35,
		Aspect:      16.0 / 9.0,
		FOVY:        1.0472, // ~60 degrees
		Near:        0.5,
		Far:         120,
	}
}

// BuildScene creates a deterministic scene engineered so large boxes and
// boundary objects repeatedly straddle the frustum planes as the camera
// follows a curved path.
func BuildScene() []Object {
	rng := rand.New(rand.NewSource(20261128))
	objects := make([]Object, 0, 96)

	add := func(name, color string, center, half geom.Vec3) {
		objects = append(objects, Object{
			ID:     len(objects),
			Name:   name,
			Box:    geom.NewAABB(center, half),
			Color:  color,
			Radius: half.Length(),
		})
	}

	// Roadside poles hugging both sides of the path: their centers swing
	// just outside the side planes while their boxes still overlap.
	for i := 0; i < 26; i++ {
		z := -8 - float64(i)*3.4
		side := -1.0
		if i%2 == 0 {
			side = 1
		}
		jitter := (rng.Float64() - 0.5) * 1.2
		center := geom.V(side*(7.5+jitter), 2.2, z)
		add(poleName(i), "#3aa0ff", center, geom.V(0.7, 2.4, 0.7))
	}

	// Large overhead gantries that span across the frustum; center can sit
	// above the top plane while the lower edge remains on screen.
	for i := 0; i < 7; i++ {
		z := -18 - float64(i)*13
		add(gantryName(i), "#ffb02e", geom.V(0, 8.5, z), geom.V(11, 1.6, 1.4))
	}

	// Boundary wall segments: big boxes flush with the left and right planes.
	for i := 0; i < 10; i++ {
		z := -12 - float64(i)*8
		side := -9.5
		if i%2 == 0 {
			side = 9.5
		}
		add(wallName(i), "#7ee787", geom.V(float64(side), 3, z), geom.V(1.2, 3.2, 2.6))
	}

	// Small scattered props near the far plane to stress far-plane culling.
	for i := 0; i < 16; i++ {
		x := (rng.Float64() - 0.5) * 16
		z := -70 - rng.Float64()*40
		y := 0.6 + rng.Float64()*2
		add(propName(i), "#c084fc", geom.V(x, y, z), geom.V(0.5, 0.5, 0.5))
	}

	return objects
}

func poleName(i int) string   { return "pole-" + itoa(i) }
func gantryName(i int) string { return "gantry-" + itoa(i) }
func wallName(i int) string   { return "wall-" + itoa(i) }
func propName(i int) string   { return "prop-" + itoa(i) }

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
