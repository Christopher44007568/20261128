package mesh

import "weathering/internal/math32"

// faceFrame describes one box face through its center and two in-plane axes.
// u x v always equals the outward normal, so (u, v) triangles face outward.
type faceFrame struct {
	name     string
	center   math32.Vec3
	u, v     math32.Vec3
	extentU  float32
	extentV  float32
	col, row int
}

// NewCabinet builds a standing cabinet box. Every face gets its own UV island
// in a 3x2 atlas with a gutter between islands, so the box edges are also UV
// seams even though the underlying positions are welded.
func NewCabinet(width, height, depth float32, subdiv int) *Mesh {
	hw, hh, hd := width/2, height/2, depth/2
	frames := []faceFrame{
		{name: "left", center: math32.Vec3{X: -hw, Y: hh, Z: 0},
			u: math32.Vec3{X: 0, Y: 0, Z: 1}, v: math32.Vec3{X: 0, Y: 1, Z: 0},
			extentU: hd, extentV: hh, col: 0, row: 0},
		{name: "front", center: math32.Vec3{X: 0, Y: hh, Z: hd},
			u: math32.Vec3{X: 1, Y: 0, Z: 0}, v: math32.Vec3{X: 0, Y: 1, Z: 0},
			extentU: hw, extentV: hh, col: 1, row: 0},
		{name: "right", center: math32.Vec3{X: hw, Y: hh, Z: 0},
			u: math32.Vec3{X: 0, Y: 0, Z: -1}, v: math32.Vec3{X: 0, Y: 1, Z: 0},
			extentU: hd, extentV: hh, col: 2, row: 0},
		{name: "bottom", center: math32.Vec3{X: 0, Y: 0, Z: 0},
			// u x v must point down (-Y): -X cross -Z = -Y.
			u: math32.Vec3{X: -1, Y: 0, Z: 0}, v: math32.Vec3{X: 0, Y: 0, Z: -1},
			extentU: hw, extentV: hd, col: 0, row: 1},
		{name: "top", center: math32.Vec3{X: 0, Y: height, Z: 0},
			// u x v must point up (+Y): -X cross +Z = +Y.
			u: math32.Vec3{X: -1, Y: 0, Z: 0}, v: math32.Vec3{X: 0, Y: 0, Z: 1},
			extentU: hw, extentV: hd, col: 1, row: 1},
		{name: "back", center: math32.Vec3{X: 0, Y: hh, Z: -hd},
			u: math32.Vec3{X: -1, Y: 0, Z: 0}, v: math32.Vec3{X: 0, Y: 1, Z: 0},
			extentU: hw, extentV: hh, col: 2, row: 1},
	}

	const gutter = 0.06 // fraction of an atlas cell left empty around islands
	b := NewBuilder()
	for _, f := range frames {
		atlas := func(s, t float32) UV {
			gx := float32(f.col) + gutter + (s*0.5+0.5)*(1-2*gutter)
			gy := float32(f.row) + gutter + (t*0.5+0.5)*(1-2*gutter)
			return UV{U: gx / 3, V: gy / 2}
		}
		point := func(s, t float32) math32.Vec3 {
			p := f.center
			p = math32.Add(p, math32.Scale(f.u, s*f.extentU))
			p = math32.Add(p, math32.Scale(f.v, t*f.extentV))
			return p
		}
		for i := 0; i < subdiv; i++ {
			for j := 0; j < subdiv; j++ {
				s0 := -1 + 2*float32(i)/float32(subdiv)
				s1 := -1 + 2*float32(i+1)/float32(subdiv)
				t0 := -1 + 2*float32(j)/float32(subdiv)
				t1 := -1 + 2*float32(j+1)/float32(subdiv)

				a, c := point(s0, t0), point(s1, t0)
				d, e := point(s0, t1), point(s1, t1)
				ua, uc := atlas(s0, t0), atlas(s1, t0)
				ud, ue := atlas(s0, t1), atlas(s1, t1)
				b.Triangle(a, c, e, ua, uc, ue)
				b.Triangle(a, e, d, ua, ue, ud)
			}
		}
	}
	return b.Build()
}
