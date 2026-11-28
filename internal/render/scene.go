package render

import (
	"weathering/internal/math32"
	"weathering/internal/mesh"
	"weathering/internal/weathering"
)

// Material colors for the painted metal cabinet and its aging layers.
var (
	paintRGB     = RGB{R: 42, G: 78, B: 116}   // deep blue enamel
	bareMetalRGB = RGB{R: 148, G: 142, B: 134} // exposed steel
	rustRGB      = RGB{R: 96, G: 58, B: 34}    // rust under chipped paint
	rainRGB      = RGB{R: 30, G: 40, B: 48}    // dark dried water trail
)

// RenderMode selects what the scene draws per pixel.
type RenderMode int

const (
	ModeClean RenderMode = iota
	ModeAged
	ModeMasks
)

// Scene binds a mesh, camera and weathering sampler.
type Scene struct {
	Mesh     *mesh.Mesh
	Camera   Camera
	Sampler  *weathering.Sampler
	LightDir math32.Vec3
	Mode     RenderMode
}

func mixRGB(a, b RGB, t float32) RGB {
	return RGB{
		R: lerpU8(a.R, b.R, t),
		G: lerpU8(a.G, b.G, t),
		B: lerpU8(a.B, b.B, t),
	}
}

func lerpU8(a, b uint8, t float32) uint8 {
	v := float32(a)*(1-t) + float32(b)*t
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return uint8(v + 0.5)
}

func lit(base RGB, n, lightDir math32.Vec3) RGB {
	diff := math32.Clamp01(math32.Dot(math32.Normalize(n), math32.Normalize(lightDir)))
	ambient := float32(0.32)
	k := ambient + (1-ambient)*diff
	return RGB{
		R: uint8(float32(base.R)*k + 0.5),
		G: uint8(float32(base.G)*k + 0.5),
		B: uint8(float32(base.B)*k + 0.5),
	}
}

// Render draws the whole scene into a new framebuffer.
func (s *Scene) Render(w, h int) *Framebuffer {
	fb := NewFramebuffer(w, h)
	bg := RGB{R: 228, G: 232, B: 238}
	fb.Clear(bg)

	aspect := float32(w) / float32(h)
	b := s.Camera.basis(aspect)
	m := s.Mesh

	shade := func(v Vertex) RGB { return s.shadeVertex(v) }
	for fi, face := range m.CornerPos {
		uvs := m.CornerUV[fi]
		faceNormal := math32.Normalize(math32.Cross(
			math32.Sub(m.Positions[face[1]], m.Positions[face[0]]),
			math32.Sub(m.Positions[face[2]], m.Positions[face[0]]),
		))
		vs := [3]Vertex{}
		for i := 0; i < 3; i++ {
			pid := face[i]
			vs[i] = Vertex{
				Pos:        m.Positions[pid],
				Normal:     m.Normals[pid],
				FaceNormal: faceNormal,
				Convexity:  s.Sampler.Convexity(pid),
			}
			_ = uvs[i] // UVs intentionally unused at shading time (world space)
		}
		fb.DrawTriangle(b, vs[0], vs[1], vs[2], shade)
	}
	return fb
}

func (s *Scene) shadeVertex(v Vertex) RGB {
	masks := s.Sampler.Sample(v.Pos, v.FaceNormal, v.Convexity)
	switch s.Mode {
	case ModeMasks:
		return RGB{
			R: uint8(masks.Wear * 255),
			G: uint8(masks.Rain * 255),
			B: uint8(masks.Chipping * 255),
		}
	case ModeClean:
		return lit(paintRGB, v.Normal, s.LightDir)
	default:
		// Chipping cuts through paint to rust then bare metal; rain darkens
		// the surface; wear lightens it toward abraded steel.
		base := paintRGB
		base = mixRGB(base, rustRGB, masks.Chipping)
		base = mixRGB(base, bareMetalRGB, masks.Chipping*0.6)
		base = mixRGB(base, rainRGB, masks.Rain*0.7)
		base = mixRGB(base, bareMetalRGB, masks.Wear*0.55)
		return lit(base, v.Normal, s.LightDir)
	}
}
