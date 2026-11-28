package scene

import "math"

type Vec3 struct {
	X, Y, Z float64
}

func vec3(v [3]float64) Vec3 {
	return Vec3{X: v[0], Y: v[1], Z: v[2]}
}

func (v Vec3) Add(other Vec3) Vec3 {
	return Vec3{v.X + other.X, v.Y + other.Y, v.Z + other.Z}
}

func (v Vec3) Sub(other Vec3) Vec3 {
	return Vec3{v.X - other.X, v.Y - other.Y, v.Z - other.Z}
}

func (v Vec3) Mul(scalar float64) Vec3 {
	return Vec3{v.X * scalar, v.Y * scalar, v.Z * scalar}
}

func (v Vec3) Dot(other Vec3) float64 {
	return v.X*other.X + v.Y*other.Y + v.Z*other.Z
}

func (v Vec3) Cross(other Vec3) Vec3 {
	return Vec3{
		X: v.Y*other.Z - v.Z*other.Y,
		Y: v.Z*other.X - v.X*other.Z,
		Z: v.X*other.Y - v.Y*other.X,
	}
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.Dot(v))
}

func (v Vec3) Normalize() Vec3 {
	length := v.Length()
	if length < 1e-12 {
		return Vec3{}
	}
	return v.Mul(1 / length)
}

func degrees(value float64) float64 {
	return value * math.Pi / 180
}

func transformPoint(point Vec3, object Object) Vec3 {
	point = Vec3{
		X: point.X * object.Scale[0],
		Y: point.Y * object.Scale[1],
		Z: point.Z * object.Scale[2],
	}
	rx := degrees(object.Rotation[0])
	ry := degrees(object.Rotation[1])
	rz := degrees(object.Rotation[2])

	y := point.Y*math.Cos(rx) - point.Z*math.Sin(rx)
	z := point.Y*math.Sin(rx) + point.Z*math.Cos(rx)
	point.Y, point.Z = y, z

	x := point.X*math.Cos(ry) + point.Z*math.Sin(ry)
	z = -point.X*math.Sin(ry) + point.Z*math.Cos(ry)
	point.X, point.Z = x, z

	x = point.X*math.Cos(rz) - point.Y*math.Sin(rz)
	y = point.X*math.Sin(rz) + point.Y*math.Cos(rz)
	point.X, point.Y = x, y

	return point.Add(vec3(object.Position))
}

type viewCamera struct {
	position Vec3
	forward  Vec3
	right    Vec3
	up       Vec3
	focal    float64
	width    int
	height   int
}

func newViewCamera(camera Camera, width, height int) (viewCamera, error) {
	position := vec3(camera.Position)
	target := vec3(camera.Target)
	forward := target.Sub(position)
	if forward.Length() < 1e-9 {
		return viewCamera{}, errInvalidCamera("position and target coincide")
	}
	forward = forward.Normalize()
	upHint := vec3(camera.Up).Normalize()
	if upHint.Length() < 1e-9 {
		return viewCamera{}, errInvalidCamera("up vector is zero")
	}
	right := forward.Cross(upHint).Normalize()
	if right.Length() < 1e-9 {
		return viewCamera{}, errInvalidCamera("up vector is parallel to view direction")
	}
	up := right.Cross(forward).Normalize()
	focal := 1 / math.Tan(degrees(camera.FOV)/2)
	return viewCamera{
		position: position,
		forward:  forward,
		right:    right,
		up:       up,
		focal:    focal,
		width:    width,
		height:   height,
	}, nil
}

type projected struct {
	X, Y, Depth float64
	Visible     bool
}

func (c viewCamera) project(point Vec3) projected {
	relative := point.Sub(c.position)
	depth := relative.Dot(c.forward)
	if depth <= 0.05 {
		return projected{Depth: depth}
	}
	halfHeight := float64(c.height) * 0.5
	x := float64(c.width)*0.5 + relative.Dot(c.right)*c.focal*halfHeight/depth
	y := float64(c.height)*0.5 - relative.Dot(c.up)*c.focal*halfHeight/depth
	return projected{X: x, Y: y, Depth: depth, Visible: true}
}

type cameraError string

func (e cameraError) Error() string { return string(e) }

func errInvalidCamera(message string) error {
	return cameraError("invalid camera: " + message)
}
