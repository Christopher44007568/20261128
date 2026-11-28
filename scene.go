package main

import "math"

// Vec3 is a minimal float64 3D vector used by the software renderer.
type Vec3 struct {
	X, Y, Z float64
}

// Material is an opaque, untextured surface material.
type Material struct {
	Name  string
	Color [3]uint8
}

// Mesh is a triangle mesh whose local vertices live inside the unit cube.
type Mesh struct {
	Name  string
	Verts []Vec3
	Tris  [][3]int
}

// Instance places a unit-cube mesh in the world with axis-aligned extents.
type Instance struct {
	ID       int
	Mesh     string
	Material int
	Center   Vec3
	Half     Vec3
}

// AABB is an axis-aligned bounding box in world space.
type AABB struct {
	Min Vec3
	Max Vec3
}

// WorldBounds returns the exact world-space AABB of an axis-aligned instance.
func (in Instance) WorldBounds() AABB {
	return AABB{
		Min: Vec3{in.Center.X - in.Half.X, in.Center.Y - in.Half.Y, in.Center.Z - in.Half.Z},
		Max: Vec3{in.Center.X + in.Half.X, in.Center.Y + in.Half.Y, in.Center.Z + in.Half.Z},
	}
}

// Camera is an orthographic camera. Lower values of Z are closer to the camera.
type Camera struct {
	Width       int
	Height      int
	Left, Right float64
	Bottom, Top float64
	Near, Far   float64
	Background  [3]uint8
}

func (c Camera) pixelWidth() float64  { return (c.Right - c.Left) / float64(c.Width) }
func (c Camera) pixelHeight() float64 { return (c.Top - c.Bottom) / float64(c.Height) }

// Project maps a world point to screen pixel coordinates while retaining depth.
func (c Camera) Project(p Vec3) (x, y, z float64) {
	x = (p.X - c.Left) / (c.Right - c.Left) * float64(c.Width)
	y = float64(c.Height) - (p.Y-c.Bottom)/(c.Top-c.Bottom)*float64(c.Height)
	return x, y, p.Z
}

// Intersects reports whether two inclusive AABBs overlap. Boundary contact counts.
func (b AABB) Intersects(o AABB) bool {
	return b.Min.X <= o.Max.X && b.Max.X >= o.Min.X &&
		b.Min.Y <= o.Max.Y && b.Max.Y >= o.Min.Y &&
		b.Min.Z <= o.Max.Z && b.Max.Z >= o.Min.Z
}

// FrustumBounds is the inclusive world-space view volume of an ortho camera.
func (c Camera) FrustumBounds() AABB {
	return AABB{
		Min: Vec3{X: c.Left, Y: c.Bottom, Z: c.Near},
		Max: Vec3{X: c.Right, Y: c.Top, Z: c.Far},
	}
}

func quadMesh() Mesh {
	return Mesh{
		Name: "quad",
		Verts: []Vec3{
			{-1, -1, 0}, {1, -1, 0}, {1, 1, 0}, {-1, 1, 0},
		},
		Tris: [][3]int{{0, 1, 2}, {0, 2, 3}},
	}
}

func triMesh() Mesh {
	return Mesh{
		Name: "triangle",
		Verts: []Vec3{
			{-1, -1, 0}, {1, -1, 0}, {0, 1, 0},
		},
		Tris: [][3]int{{0, 1, 2}},
	}
}

func approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}
