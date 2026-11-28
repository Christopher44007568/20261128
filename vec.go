package main

import "math"

// Vec3 is a three-component vector used for positions, directions and colors.
type Vec3 struct {
	X float64
	Y float64
	Z float64
}

func NewVec3(x, y, z float64) Vec3 {
	return Vec3{X: x, Y: y, Z: z}
}

func (left Vec3) Add(right Vec3) Vec3 {
	return Vec3{left.X + right.X, left.Y + right.Y, left.Z + right.Z}
}

func (left Vec3) Sub(right Vec3) Vec3 {
	return Vec3{left.X - right.X, left.Y - right.Y, left.Z - right.Z}
}

func (left Vec3) Mul(right Vec3) Vec3 {
	return Vec3{left.X * right.X, left.Y * right.Y, left.Z * right.Z}
}

func (value Vec3) Scale(scale float64) Vec3 {
	return Vec3{value.X * scale, value.Y * scale, value.Z * scale}
}

func (value Vec3) Dot(other Vec3) float64 {
	return value.X*other.X + value.Y*other.Y + value.Z*other.Z
}

func (value Vec3) Cross(other Vec3) Vec3 {
	return Vec3{
		value.Y*other.Z - value.Z*other.Y,
		value.Z*other.X - value.X*other.Z,
		value.X*other.Y - value.Y*other.X,
	}
}

func (value Vec3) Length() float64 {
	return math.Sqrt(value.Dot(value))
}

func (value Vec3) Normalize() Vec3 {
	length := value.Length()
	if length < 1e-12 {
		return Vec3{}
	}
	return value.Scale(1 / length)
}

func (value Vec3) Luminance() float64 {
	return 0.2126*value.X + 0.7152*value.Y + 0.0722*value.Z
}

func (value Vec3) MaxComponent() float64 {
	return math.Max(value.X, math.Max(value.Y, value.Z))
}

func (value Vec3) MinComponent() float64 {
	return math.Min(value.X, math.Min(value.Y, value.Z))
}

func (value Vec3) Clamp(low, high float64) Vec3 {
	return Vec3{
		X: clamp(value.X, low, high),
		Y: clamp(value.Y, low, high),
		Z: clamp(value.Z, low, high),
	}
}

func (value Vec3) EnsurePositive(epsilon float64) Vec3 {
	return Vec3{
		X: math.Max(value.X, epsilon),
		Y: math.Max(value.Y, epsilon),
		Z: math.Max(value.Z, epsilon),
	}
}

func (value Vec3) Exp() Vec3 {
	return Vec3{math.Exp(value.X), math.Exp(value.Y), math.Exp(value.Z)}
}

func LerpVec3(start, end Vec3, amount float64) Vec3 {
	return start.Add(end.Sub(start).Scale(amount))
}

func clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func smoothstep(low, high, value float64) float64 {
	amount := clamp((value-low)/(high-low), 0, 1)
	return amount * amount * (3 - 2*amount)
}

// Ray uses a normalized direction.
type Ray struct {
	Origin    Vec3
	Direction Vec3
}

func NewRay(origin, direction Vec3) Ray {
	return Ray{Origin: origin, Direction: direction.Normalize()}
}

func (ray Ray) At(distance float64) Vec3 {
	return ray.Origin.Add(ray.Direction.Scale(distance))
}

// Bounds is an axis-aligned bounding box.
type Bounds struct {
	Min Vec3
	Max Vec3
}

func (bounds Bounds) Size() Vec3 {
	return bounds.Max.Sub(bounds.Min)
}

func (bounds Bounds) Center() Vec3 {
	return bounds.Min.Add(bounds.Max).Scale(0.5)
}

func (bounds Bounds) Contains(point Vec3) bool {
	return point.X >= bounds.Min.X && point.X <= bounds.Max.X &&
		point.Y >= bounds.Min.Y && point.Y <= bounds.Max.Y &&
		point.Z >= bounds.Min.Z && point.Z <= bounds.Max.Z
}

func (bounds Bounds) Expanded(amount float64) Bounds {
	return Bounds{
		Min: bounds.Min.Sub(Vec3{amount, amount, amount}),
		Max: bounds.Max.Add(Vec3{amount, amount, amount}),
	}
}

// Intersect returns the near and far distances of a ray/bounds overlap.
func (bounds Bounds) Intersect(ray Ray) (near float64, far float64, hit bool) {
	near = math.Inf(-1)
	far = math.Inf(1)

	origin := [3]float64{ray.Origin.X, ray.Origin.Y, ray.Origin.Z}
	direction := [3]float64{ray.Direction.X, ray.Direction.Y, ray.Direction.Z}
	minimum := [3]float64{bounds.Min.X, bounds.Min.Y, bounds.Min.Z}
	maximum := [3]float64{bounds.Max.X, bounds.Max.Y, bounds.Max.Z}

	for axis := 0; axis < 3; axis++ {
		if math.Abs(direction[axis]) < 1e-12 {
			if origin[axis] < minimum[axis] || origin[axis] > maximum[axis] {
				return 0, 0, false
			}
			continue
		}

		inverse := 1 / direction[axis]
		first := (minimum[axis] - origin[axis]) * inverse
		second := (maximum[axis] - origin[axis]) * inverse
		if first > second {
			first, second = second, first
		}
		near = math.Max(near, first)
		far = math.Min(far, second)
		if near > far {
			return 0, 0, false
		}
	}

	return near, far, true
}
