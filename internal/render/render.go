package render

import (
	"math"

	"lensflare/internal/scene"
	"lensflare/internal/vec"
)

// Frame holds linear HDR color plus a linear depth buffer (ray parameter t).
type Frame struct {
	W, H  int
	Color []vec.V3
	Depth []float64
}

func NewFrame(w, h int) *Frame {
	return &Frame{
		W:     w,
		H:     h,
		Color: make([]vec.V3, w*h),
		Depth: make([]float64, w*h),
	}
}

func (f *Frame) idx(x, y int) int { return y*f.W + x }

// Camera builds primary rays from a pinhole model.
type Camera struct {
	origin, forward, right, up vec.V3
	halfH                      float64
}

func NewCamera(s *scene.Scene) *Camera {
	fwd := s.CameraTarget.Sub(s.CameraPos).Normalize()
	right := fwd.Cross(vec.New(0, 1, 0)).Normalize()
	up := right.Cross(fwd).Normalize()
	halfH := math.Tan(s.FOV / 2)
	return &Camera{origin: s.CameraPos, forward: fwd, right: right, up: up, halfH: halfH}
}

func (c *Camera) ray(f *Frame, px, py int) scene.Ray {
	aspect := float64(f.W) / float64(f.H)
	u := (float64(px)+0.5)/float64(f.W)*2 - 1
	v := 1 - (float64(py)+0.5)/float64(f.H)*2
	dir := c.forward.
		Add(c.right.Scale(u * c.halfH * aspect)).
		Add(c.up.Scale(v * c.halfH)).
		Normalize()
	return scene.Ray{Origin: c.origin, Dir: dir}
}

// Render traces every pixel and fills HDR color and depth.
func Render(s *scene.Scene, f *Frame) {
	cam := NewCamera(s)
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := f.idx(x, y)
			ray := cam.ray(f, x, y)
			h, ok := s.Intersect(ray)
			if !ok {
				f.Color[i] = vec.New(0.02, 0.02, 0.03)
				f.Depth[i] = math.Inf(1)
				continue
			}
			f.Depth[i] = h.T
			f.Color[i] = shade(s, h)
		}
	}
}

func shade(s *scene.Scene, h scene.Hit) vec.V3 {
	if h.Emissive.Len2() > 0 {
		return h.Emissive
	}
	ambient := 0.08
	toLight := s.LightPos.Sub(h.Point)
	dist := toLight.Len()
	dir := toLight.Normalize()

	light := ambient
	if !s.Occluded(h.Point) {
		ndl := math.Max(0, h.Normal.Dot(dir))
		// Quadratic falloff keeps ordinary walls mid-tone despite the
		// high HDR intensity needed for a believable lamp.
		atten := 1 / (1 + 0.05*dist + 0.06*dist*dist)
		light += ndl * s.LightColor.Luminance() * atten
	}
	return h.Albedo.Scale(light)
}
