package main

import (
	"fmt"
	"math"
)

// Tile dimensions in metres (on the slope surface).
const (
	tileW   = 0.30 // tile width along the eave
	tileL   = 0.44 // tile length up the slope
	gauge   = 0.32 // row pitch; headlap = tileL - gauge
	minArea = 1e-4 // drop degenerate slivers
)

// Face is one planar roof slope. U runs along the eave, V runs up-slope;
// both are unit vectors so UV coordinates are metric on the surface.
type Face struct {
	Name   string
	Origin Vec3
	U, V   Vec3
	Normal Vec3
	Poly   []Vec2 // convex CCW slope boundary in local UV
	Fill   [3]uint8
	Line   [3]uint8
	Tiles  []*Tile
}

type Tile struct {
	Face     *Face
	Row, Col int
	ID       int
	Poly     []Vec2 // clipped tile polygon in face-local UV
	Cut      bool   // true when clipped by ridge / valley / gable
}

// Roof edge lines in world coordinates, set by buildRoof.
var (
	ridgeMain [2]Vec3
	ridgeWing [2]Vec3
	valleyL   [2]Vec3
	valleyR   [2]Vec3
)

func (f *Face) ToWorld(q Vec2) Vec3 {
	return f.Origin.Add(f.U.Scale(q.X)).Add(f.V.Scale(q.Y))
}

func (f *Face) ToLocal(p Vec3) Vec2 {
	d := p.Sub(f.Origin)
	return Vec2{d.Dot(f.U), d.Dot(f.V)}
}

func (f *Face) SlopePct() int {
	rise := math.Abs(f.V.Z)
	run := math.Sqrt(f.V.X*f.V.X + f.V.Y*f.V.Y)
	return int(math.Round(rise / run * 100))
}

// newFace builds a face from a world-space polygon lying on one plane.
func newFace(name string, origin, u, v Vec3, world []Vec3, fill, line [3]uint8) *Face {
	f := &Face{Name: name, Origin: origin, U: u.Norm(), V: v.Norm(), Fill: fill, Line: line}
	f.Normal = f.U.Cross(f.V).Norm()
	for _, p := range world {
		f.Poly = append(f.Poly, f.ToLocal(p))
	}
	f.Poly = ensureCCW(f.Poly)
	assertConvex(f.Poly)
	return f
}

// buildRoof creates a cross-gable roof: a main gable plus a crossing wing.
// The wing intersection produces two valleys on the main front slope, which
// is therefore modelled as two convex faces (left / right of the wing).
func buildRoof() []*Face {
	const (
		mainHalfW = 3.35 // main roof half width (X)
		eaveY     = 2.2  // main eave distance from ridge axis
		ridgeZ    = 1.65 // main ridge height
		wingHalfW = 0.9  // wing half width
		wingEndY  = 4.6  // wing gable end
		wingZ     = 1.35 // wing ridge height
	)
	// Valley lines: intersection of the main front plane (z = ridgeZ - 0.75y)
	// with each wing plane (z = wingZ ± 1.5x). Both run from the eave corner
	// (±wingHalfW, eaveY, 0) to the ridge junction (0, 0.4, wingZ).
	jy := (ridgeZ - wingZ) / (ridgeZ / eaveY) // y of ridge junction = 0.4

	mk := func(x, y, z float64) Vec3 { return Vec3{x, y, z} }

	ridgeMain = [2]Vec3{mk(-mainHalfW, 0, ridgeZ), mk(mainHalfW, 0, ridgeZ)}
	ridgeWing = [2]Vec3{mk(0, jy, wingZ), mk(0, wingEndY, wingZ)}
	valleyL = [2]Vec3{mk(-wingHalfW, eaveY, 0), mk(0, jy, wingZ)}
	valleyR = [2]Vec3{mk(wingHalfW, eaveY, 0), mk(0, jy, wingZ)}

	f1 := newFace("F1-MAIN-BACK",
		mk(0, -eaveY, 0), mk(1, 0, 0), mk(0, eaveY, ridgeZ),
		[]Vec3{mk(-mainHalfW, -eaveY, 0), mk(mainHalfW, -eaveY, 0),
			mk(mainHalfW, 0, ridgeZ), mk(-mainHalfW, 0, ridgeZ)},
		[3]uint8{107, 142, 196}, [3]uint8{63, 90, 138})

	f2 := newFace("F2-MAIN-FRONT-L",
		mk(0, eaveY, 0), mk(1, 0, 0), mk(0, -eaveY, ridgeZ),
		[]Vec3{mk(-mainHalfW, eaveY, 0), mk(-wingHalfW, eaveY, 0),
			mk(0, jy, wingZ), mk(0, 0, ridgeZ), mk(-mainHalfW, 0, ridgeZ)},
		[3]uint8{176, 138, 94}, [3]uint8{122, 90, 56})

	f3 := newFace("F3-MAIN-FRONT-R",
		mk(0, eaveY, 0), mk(1, 0, 0), mk(0, -eaveY, ridgeZ),
		[]Vec3{mk(wingHalfW, eaveY, 0), mk(mainHalfW, eaveY, 0),
			mk(mainHalfW, 0, ridgeZ), mk(0, 0, ridgeZ), mk(0, jy, wingZ)},
		[3]uint8{87, 160, 139}, [3]uint8{52, 110, 94})

	f4 := newFace("F4-WING-L",
		mk(-wingHalfW, eaveY, 0), mk(0, 1, 0), mk(wingHalfW, 0, wingZ),
		[]Vec3{mk(-wingHalfW, eaveY, 0), mk(-wingHalfW, wingEndY, 0),
			mk(0, wingEndY, wingZ), mk(0, jy, wingZ)},
		[3]uint8{143, 190, 106}, [3]uint8{96, 138, 66})

	f5 := newFace("F5-WING-R",
		mk(wingHalfW, eaveY, 0), mk(0, 1, 0), mk(-wingHalfW, 0, wingZ),
		[]Vec3{mk(wingHalfW, wingEndY, 0), mk(wingHalfW, eaveY, 0),
			mk(0, jy, wingZ), mk(0, wingEndY, wingZ)},
		[3]uint8{196, 160, 107}, [3]uint8{138, 108, 64})

	return []*Face{f1, f2, f3, f4, f5}
}

// generateTiles lays out the row/column grid on every face and clips each
// tile rectangle against the face polygon. Edge tiles keep their clipped
// polygon: geometry is cut, never scaled, so every tile stays on the roof.
func generateTiles(faces []*Face) {
	id := 0
	for _, f := range faces {
		min, max := bbox2(f.Poly)
		c0 := int(math.Floor(min.X / tileW))
		c1 := int(math.Ceil(max.X / tileW))
		r0 := int(math.Floor(min.Y / gauge))
		r1 := int(math.Ceil(max.Y / gauge))
		for r := r0; r < r1; r++ {
			for c := c0; c < c1; c++ {
				rect := []Vec2{
					{float64(c) * tileW, float64(r) * gauge},
					{float64(c+1) * tileW, float64(r) * gauge},
					{float64(c+1) * tileW, float64(r)*gauge + tileL},
					{float64(c) * tileW, float64(r)*gauge + tileL},
				}
				poly := clipConvex(rect, f.Poly)
				if len(poly) < 3 || polyArea(poly) < minArea {
					continue
				}
				f.Tiles = append(f.Tiles, &Tile{
					Face: f, Row: r, Col: c - c0, ID: id,
					Poly: poly,
					Cut:  polyArea(poly) < 0.999*tileW*tileL,
				})
				id++
			}
		}
	}
}

func (t *Tile) Label() string { return fmt.Sprintf("R%d C%d", t.Row, t.Col) }
