package scene

import (
	"math"

	"lensflare/internal/vec"
)

// Material describes a matte surface.
type Material struct {
	Albedo vec.V3
	// Checker scales > 0 enable a two-tone checker pattern.
	Checker      float64
	CheckerColor vec.V3
}

type box struct {
	min, max vec.V3
	mat      Material
}

type cylinder struct {
	center     vec.V3
	radius     float64
	halfHeight float64
	mat        Material
}

type lamp struct {
	center   vec.V3
	radius   float64
	emissive vec.V3
}

// Scene holds all geometry and the moving occluder state.
type Scene struct {
	roomMin vec.V3
	roomMax vec.V3
	boxes   []box
	pillar  cylinder
	lamp    lamp

	LightPos     vec.V3
	LightColor   vec.V3
	CameraPos    vec.V3
	CameraTarget vec.V3
	FOV          float64
}

// New builds the room, lamp and pillar. The pillar slides along X so that it
// passes in front of the lamp over the course of an animation.
func New() *Scene {
	s := &Scene{
		roomMin: vec.New(-5, 0, -7),
		roomMax: vec.New(5, 4, 3),
		boxes: []box{
			{
				min: vec.New(1.6, 0, -6.6),
				max: vec.New(3.1, 1.1, -5.6),
				mat: Material{Albedo: vec.New(0.35, 0.22, 0.15)},
			},
			{
				min: vec.New(-3.2, 0, -4.2),
				max: vec.New(-2.4, 0.7, -3.4),
				mat: Material{Albedo: vec.New(0.2, 0.3, 0.42)},
			},
		},
		pillar: cylinder{
			center:     vec.New(0, 1.5, -3.2),
			radius:     0.85,
			halfHeight: 2.0,
			mat:        Material{Albedo: vec.New(0.55, 0.52, 0.48)},
		},
		lamp: lamp{
			center:   vec.New(0, 2.6, -4.5),
			radius:   0.32,
			emissive: vec.New(12, 11, 9.5),
		},
		LightPos:     vec.New(0, 2.6, -4.5),
		LightColor:   vec.New(12, 11, 9.5),
		CameraPos:    vec.New(1.2, 1.8, 1.6),
		CameraTarget: vec.New(-0.7, 2.2, -4.5),
		FOV:          55 * math.Pi / 180,
	}
	return s
}

// SetPillarX slides the pillar horizontally (used per animation frame).
func (s *Scene) SetPillarX(x float64) {
	s.pillar.center.X = x
}

// LampRadius exposes the lamp sphere radius for depth-based occlusion tests.
func (s *Scene) LampRadius() float64 { return s.lamp.radius }

// SetPillarRadius adjusts the occluder radius.
func (s *Scene) SetPillarRadius(r float64) { s.pillar.radius = r }

func patternAt(mat Material, p vec.V3, n vec.V3) vec.V3 {
	if mat.Checker <= 0 {
		return mat.Albedo
	}
	// Project onto the plane's two dominant axes.
	var u, v float64
	if math.Abs(n.Y) > 0.9 {
		u, v = p.X, p.Z
	} else if math.Abs(n.X) > 0.9 {
		u, v = p.Z, p.Y
	} else {
		u, v = p.X, p.Y
	}
	c := int(math.Floor(u/mat.Checker)) + int(math.Floor(v/mat.Checker))
	if c&1 == 0 {
		return mat.Albedo
	}
	return mat.CheckerColor
}

// Intersect traces a ray against all scene geometry.
func (s *Scene) Intersect(r Ray) (Hit, bool) {
	best := math.Inf(1)
	var out Hit
	hit := false

	consider := func(t float64, albedo, emissive vec.V3, n vec.V3) {
		if t < best {
			best = t
			out = Hit{
				T:        t,
				Point:    r.At(t),
				Normal:   n,
				Albedo:   albedo,
				Emissive: emissive,
			}
			hit = true
		}
	}

	if t, ok := intersectAABB(s.roomMin, s.roomMax, r); ok {
		p := r.At(t)
		n := s.roomNormal(p)
		mat := Material{
			Albedo:       vec.New(0.3, 0.29, 0.28),
			Checker:      1,
			CheckerColor: vec.New(0.2, 0.2, 0.2),
		}
		if math.Abs(n.Y+1) < 0.5 {
			mat = Material{
				Albedo:       vec.New(0.26, 0.26, 0.28),
				Checker:      1,
				CheckerColor: vec.New(0.17, 0.17, 0.19),
			}
		}
		consider(t, patternAt(mat, p, n), vec.V3{}, n)
	}

	for _, b := range s.boxes {
		if t, ok := intersectAABB(b.min, b.max, r); ok {
			p := r.At(t)
			consider(t, patternAt(b.mat, p, boxNormal(b, p)), vec.V3{}, boxNormal(b, p))
		}
	}

	if t, ok := intersectCylinderSide(s.pillar.center, s.pillar.radius, s.pillar.halfHeight, r); ok {
		p := r.At(t)
		consider(t, s.pillar.mat.Albedo, vec.V3{}, s.cylinderNormal(p))
	}

	if t, ok := intersectSphere(s.lamp.center, s.lamp.radius, r); ok {
		p := r.At(t)
		n := p.Sub(s.lamp.center).Normalize()
		consider(t, vec.New(1, 1, 1), s.lamp.emissive, n)
	}

	return out, hit
}

func (s *Scene) roomNormal(p vec.V3) vec.V3 {
	eps := 1e-3
	switch {
	case p.X <= s.roomMin.X+eps:
		return vec.New(1, 0, 0)
	case p.X >= s.roomMax.X-eps:
		return vec.New(-1, 0, 0)
	case p.Y <= s.roomMin.Y+eps:
		return vec.New(0, 1, 0)
	case p.Y >= s.roomMax.Y-eps:
		return vec.New(0, -1, 0)
	case p.Z <= s.roomMin.Z+eps:
		return vec.New(0, 0, 1)
	default:
		return vec.New(0, 0, -1)
	}
}

func boxNormal(b box, p vec.V3) vec.V3 {
	eps := 1e-3
	c := b.min.Add(b.max).Scale(0.5)
	d := p.Sub(c)
	half := b.max.Sub(c)
	switch {
	case math.Abs(d.X) >= half.X-eps:
		return vec.New(math.Copysign(1, d.X), 0, 0)
	case math.Abs(d.Y) >= half.Y-eps:
		return vec.New(0, math.Copysign(1, d.Y), 0)
	default:
		return vec.New(0, 0, math.Copysign(1, d.Z))
	}
}

func (s *Scene) cylinderNormal(p vec.V3) vec.V3 {
	c := s.pillar.center
	return vec.New(p.X-c.X, 0, p.Z-c.Z).Normalize()
}

// Occluded reports whether the straight path from surface point p to the
// lamp is blocked by the pillar (the only dynamic caster).
func (s *Scene) Occluded(p vec.V3) bool {
	toLight := s.LightPos.Sub(p)
	dist := toLight.Len()
	ray := Ray{Origin: p.Add(toLight.Normalize().Scale(1e-3)), Dir: toLight.Normalize()}
	t, ok := intersectCylinderSide(s.pillar.center, s.pillar.radius, s.pillar.halfHeight, ray)
	if !ok {
		return false
	}
	// A surface point on the pillar itself starts inside its own cylinder;
	// ignore that first self-hit so the pillar is not shaded as self-shadowed.
	dx := p.X - s.pillar.center.X
	dz := p.Z - s.pillar.center.Z
	onPillar := dx*dx+dz*dz <= (s.pillar.radius+0.02)*(s.pillar.radius+0.02) &&
		p.Y >= s.pillar.center.Y-s.pillar.halfHeight &&
		p.Y <= s.pillar.center.Y+s.pillar.halfHeight
	if onPillar {
		return false
	}
	return t < dist-1e-3
}
