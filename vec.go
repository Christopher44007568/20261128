package main

import "math"

type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func V(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (v Vec3) Add(o Vec3) Vec3 {
	return Vec3{X: v.X + o.X, Y: v.Y + o.Y, Z: v.Z + o.Z}
}

func (v Vec3) Sub(o Vec3) Vec3 {
	return Vec3{X: v.X - o.X, Y: v.Y - o.Y, Z: v.Z - o.Z}
}

func (v Vec3) Mul(s float64) Vec3 {
	return Vec3{X: v.X * s, Y: v.Y * s, Z: v.Z * s}
}

func (v Vec3) Dot(o Vec3) float64 {
	return v.X*o.X + v.Y*o.Y + v.Z*o.Z
}

func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{
		X: v.Y*o.Z - v.Z*o.Y,
		Y: v.Z*o.X - v.X*o.Z,
		Z: v.X*o.Y - v.Y*o.X,
	}
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.Dot(v))
}

func (v Vec3) Normalize() Vec3 {
	n := v.Length()
	if n < 1e-15 {
		return Vec3{}
	}
	return v.Mul(1 / n)
}

func (v Vec3) Clamp(min, max float64) Vec3 {
	return Vec3{
		X: math.Max(min, math.Min(max, v.X)),
		Y: math.Max(min, math.Min(max, v.Y)),
		Z: math.Max(min, math.Min(max, v.Z)),
	}
}

type Ray struct {
	Origin Vec3
	Dir    Vec3
}

func (r Ray) At(t float64) Vec3 {
	return r.Origin.Add(r.Dir.Mul(t))
}

type Box struct {
	Min Vec3
	Max Vec3
}

func (b Box) Center() Vec3 {
	return b.Min.Add(b.Max).Mul(0.5)
}

func (b Box) Size() Vec3 {
	return b.Max.Sub(b.Min)
}

func (b Box) Contains(p Vec3) bool {
	return p.X >= b.Min.X && p.X <= b.Max.X &&
		p.Y >= b.Min.Y && p.Y <= b.Max.Y &&
		p.Z >= b.Min.Z && p.Z <= b.Max.Z
}

type BoxHit struct {
	Enter       float64
	Exit        float64
	EnterNormal Vec3
	ExitNormal  Vec3
	Hit         bool
}

func IntersectBox(ray Ray, box Box, tMin, tMax float64) BoxHit {
	enter := tMin
	exit := tMax
	enterNormal := Vec3{}
	exitNormal := Vec3{}

	if math.Abs(ray.Dir.X) < 1e-15 {
		if ray.Origin.X < box.Min.X || ray.Origin.X > box.Max.X {
			return BoxHit{}
		}
	} else {
		inv := 1 / ray.Dir.X
		a := (box.Min.X - ray.Origin.X) * inv
		b := (box.Max.X - ray.Origin.X) * inv
		normal := V(-1, 0, 0)
		if a > b {
			a, b = b, a
			normal = V(1, 0, 0)
		}
		if a > enter {
			enter = a
			enterNormal = normal
		}
		if b < exit {
			exit = b
			exitNormal = normal.Mul(-1)
		}
	}

	if math.Abs(ray.Dir.Y) < 1e-15 {
		if ray.Origin.Y < box.Min.Y || ray.Origin.Y > box.Max.Y {
			return BoxHit{}
		}
	} else {
		inv := 1 / ray.Dir.Y
		a := (box.Min.Y - ray.Origin.Y) * inv
		b := (box.Max.Y - ray.Origin.Y) * inv
		normal := V(0, -1, 0)
		if a > b {
			a, b = b, a
			normal = V(0, 1, 0)
		}
		if a > enter {
			enter = a
			enterNormal = normal
		}
		if b < exit {
			exit = b
			exitNormal = normal.Mul(-1)
		}
	}

	if math.Abs(ray.Dir.Z) < 1e-15 {
		if ray.Origin.Z < box.Min.Z || ray.Origin.Z > box.Max.Z {
			return BoxHit{}
		}
	} else {
		inv := 1 / ray.Dir.Z
		a := (box.Min.Z - ray.Origin.Z) * inv
		b := (box.Max.Z - ray.Origin.Z) * inv
		normal := V(0, 0, -1)
		if a > b {
			a, b = b, a
			normal = V(0, 0, 1)
		}
		if a > enter {
			enter = a
			enterNormal = normal
		}
		if b < exit {
			exit = b
			exitNormal = normal.Mul(-1)
		}
	}

	if enter > exit || exit < tMin || enter > tMax {
		return BoxHit{}
	}
	return BoxHit{
		Enter:       enter,
		Exit:        exit,
		EnterNormal: enterNormal,
		ExitNormal:  exitNormal,
		Hit:         true,
	}
}
