package main

import "math"

type Material struct {
	Color    Vec3
	Specular float64
}

type Sphere struct {
	Center   Vec3
	Radius   float64
	Material Material
}

type AABB struct {
	Min      Vec3
	Max      Vec3
	Material Material
}

type Hit struct {
	T        float64
	Point    Vec3
	Normal   Vec3
	Material Material
}

type Scene struct {
	RoomHalf Vec3
	Spheres  []Sphere
	Boxes    []AABB
}

func buildScene(lightInside bool) (*Scene, Vec3) {
	roomHalf := Vec3{5, 4, 5}
	wall := 0.25
	wallMat := Material{Color: Vec3{0.72, 0.69, 0.63}, Specular: 0.05}
	floorMat := Material{Color: Vec3{0.42, 0.34, 0.27}, Specular: 0.03}
	ceilingMat := Material{Color: Vec3{0.82, 0.80, 0.74}, Specular: 0.02}

	boxes := []AABB{
		{Min: Vec3{-roomHalf.X - wall, -roomHalf.Y - wall, -roomHalf.Z - wall}, Max: Vec3{roomHalf.X + wall, -roomHalf.Y, roomHalf.Z + wall}, Material: floorMat},
		{Min: Vec3{-roomHalf.X - wall, roomHalf.Y, -roomHalf.Z - wall}, Max: Vec3{roomHalf.X + wall, roomHalf.Y + wall, roomHalf.Z + wall}, Material: ceilingMat},
		{Min: Vec3{-roomHalf.X - wall, -roomHalf.Y - wall, -roomHalf.Z - wall}, Max: Vec3{-roomHalf.X, roomHalf.Y + wall, roomHalf.Z + wall}, Material: wallMat},
		{Min: Vec3{roomHalf.X, -roomHalf.Y - wall, -roomHalf.Z - wall}, Max: Vec3{roomHalf.X + wall, roomHalf.Y + wall, roomHalf.Z + wall}, Material: wallMat},
		{Min: Vec3{-roomHalf.X - wall, -roomHalf.Y - wall, -roomHalf.Z - wall}, Max: Vec3{roomHalf.X + wall, roomHalf.Y + wall, -roomHalf.Z}, Material: wallMat},
		{Min: Vec3{-roomHalf.X - wall, -roomHalf.Y - wall, roomHalf.Z}, Max: Vec3{roomHalf.X + wall, roomHalf.Y + wall, roomHalf.Z + wall}, Material: wallMat},

		{Min: Vec3{2.0, -roomHalf.Y, -3.45}, Max: Vec3{3.55, -2.45, -2.05}, Material: Material{Color: Vec3{0.32, 0.52, 0.58}, Specular: 0.18}},
		{Min: Vec3{-3.75, -roomHalf.Y, -0.75}, Max: Vec3{-2.65, -2.55, 0.35}, Material: Material{Color: Vec3{0.62, 0.38, 0.27}, Specular: 0.10}},
		{Min: Vec3{-0.72, 0.34, 0.52}, Max: Vec3{0.12, 1.46, 1.26}, Material: Material{Color: Vec3{0.55, 0.42, 0.68}, Specular: 0.22}},
	}

	spheres := []Sphere{
		{Center: Vec3{0, 1.2, 0}, Radius: 1.05, Material: Material{Color: Vec3{0.78, 0.22, 0.18}, Specular: 0.38}},
		{Center: Vec3{-2.55, -3.1, -2.65}, Radius: 0.9, Material: Material{Color: Vec3{0.24, 0.42, 0.72}, Specular: 0.32}},
		{Center: Vec3{2.65, -3.05, 1.7}, Radius: 0.78, Material: Material{Color: Vec3{0.76, 0.62, 0.22}, Specular: 0.24}},
	}

	light := Vec3{-2.2, 2.8, 2.1}
	if lightInside {
		light = spheres[0].Center
	}
	return &Scene{RoomHalf: roomHalf, Spheres: spheres, Boxes: boxes}, light
}

func (s *Scene) intersect(origin, direction Vec3) (Hit, bool) {
	best := Hit{T: math.Inf(1)}
	found := false

	for _, sphere := range s.Spheres {
		offset := origin.Sub(sphere.Center)
		b := offset.Dot(direction)
		c := offset.Dot(offset) - sphere.Radius*sphere.Radius
		discriminant := b*b - c
		if discriminant < 0 {
			continue
		}
		sqrtDiscriminant := math.Sqrt(discriminant)
		for _, t := range []float64{-b - sqrtDiscriminant, -b + sqrtDiscriminant} {
			if t > 1e-5 && t < best.T {
				point := origin.Add(direction.Scale(t))
				best = Hit{
					T:        t,
					Point:    point,
					Normal:   point.Sub(sphere.Center).Scale(1 / sphere.Radius),
					Material: sphere.Material,
				}
				found = true
			}
		}
	}

	for _, box := range s.Boxes {
		t, ok := intersectAABB(origin, direction, box)
		if ok && t < best.T {
			point := origin.Add(direction.Scale(t))
			normal := boxNormal(point, box)
			best = Hit{T: t, Point: point, Normal: normal, Material: box.Material}
			found = true
		}
	}
	return best, found
}

func intersectAABB(origin, direction Vec3, box AABB) (float64, bool) {
	tMin := 0.0
	tMax := math.Inf(1)
	axes := []float64{direction.X, direction.Y, direction.Z}
	originAxes := []float64{origin.X, origin.Y, origin.Z}
	mins := []float64{box.Min.X, box.Min.Y, box.Min.Z}
	maxs := []float64{box.Max.X, box.Max.Y, box.Max.Z}

	for axis := 0; axis < 3; axis++ {
		if math.Abs(axes[axis]) < 1e-12 {
			if originAxes[axis] < mins[axis] || originAxes[axis] > maxs[axis] {
				return 0, false
			}
			continue
		}
		near := (mins[axis] - originAxes[axis]) / axes[axis]
		far := (maxs[axis] - originAxes[axis]) / axes[axis]
		if near > far {
			near, far = far, near
		}
		if near > tMin {
			tMin = near
		}
		if far < tMax {
			tMax = far
		}
		if tMin > tMax {
			return 0, false
		}
	}
	if tMin > 1e-5 {
		return tMin, true
	}
	if tMax > 1e-5 {
		return tMax, true
	}
	return 0, false
}

func boxNormal(point Vec3, box AABB) Vec3 {
	center := box.Min.Add(box.Max).Scale(0.5)
	half := box.Max.Sub(box.Min).Scale(0.5)
	local := point.Sub(center)
	normal := Vec3{}
	best := math.Inf(-1)
	axes := []float64{local.X / half.X, local.Y / half.Y, local.Z / half.Z}
	for axis, value := range axes {
		score := math.Abs(value)
		if score > best {
			best = score
			normal = Vec3{}
			if axis == 0 {
				normal.X = math.Copysign(1, local.X)
			} else if axis == 1 {
				normal.Y = math.Copysign(1, local.Y)
			} else {
				normal.Z = math.Copysign(1, local.Z)
			}
		}
	}
	return normal
}

func (s *Scene) lightInsideObject(point Vec3) bool {
	for _, sphere := range s.Spheres {
		if point.Sub(sphere.Center).Length() < sphere.Radius {
			return true
		}
	}
	for _, box := range s.Boxes {
		if point.X > box.Min.X && point.X < box.Max.X &&
			point.Y > box.Min.Y && point.Y < box.Max.Y &&
			point.Z > box.Min.Z && point.Z < box.Max.Z {
			return true
		}
	}
	return false
}
