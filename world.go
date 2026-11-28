package main

import "math"

// World parameters. The shadow paging hierarchy is a 6-level clipmap over a
// 512px square ground plane. Level 0 tiles are tilePx wide; every coarser
// level doubles the footprint so a coarse page is always an exact coverage
// superset of the fine pages beneath it (conservative residency invariant).
const (
	worldPx    = 512
	viewPx     = 180
	levels     = 6
	tilePx     = 16.0
	tileBase   = int(16)
	poolSlots  = 256
	frameCount = 120
)

// Tree is a circular canopy occluder. Its analytic shadow is an ellipse cast
// away from the light direction.
type Tree struct {
	X, Y   float64
	Radius float64
}

// Light has an integer generation. Pages are keyed by (generation, page id);
// switching the light bumps the generation so pages rendered under the old
// light can never satisfy a request under the new one.
type Light struct {
	Gen       int
	Angle     float64 // radians, direction the light travels toward ground
	Elevation float64 // 0..1, controls shadow elongation
}

// Direction vector (ground-plane) of the cast shadow.
func (l Light) Dir() (float64, float64) {
	return math.Cos(l.Angle), math.Sin(l.Angle)
}

// ShadowEllipse returns the center and radii of a tree's analytic shadow.
func (l Light) ShadowEllipse(t Tree) (cx, cy, rx, ry float64) {
	dx, dy := l.Dir()
	stretch := 1.0 + (1.0-l.Elevation)*2.2
	cx = t.X + dx*t.Radius*0.9*stretch
	cy = t.Y + dy*t.Radius*0.9*stretch
	rx = t.Radius * (1.15 + (1.0-l.Elevation)*1.6)
	ry = t.Radius * 0.85
	return cx, cy, rx, ry
}

// World bundles the static scene and its moving light.
type World struct {
	Trees  []Tree
	Light  Light
	Width  float64
	Height float64
}

func newWorld(trees []Tree) *World {
	return &World{
		Trees:  trees,
		Width:  worldPx,
		Height: worldPx,
		Light:  Light{Gen: 0, Angle: 0.7, Elevation: 0.45},
	}
}

// SwitchLight rotates the light to a new configuration and bumps the
// generation. Any cached page carrying the previous generation is now stale.
func (w *World) SwitchLight(angle, elevation float64) {
	w.Light.Gen++
	w.Light.Angle = angle
	w.Light.Elevation = elevation
}

// analyticShadow is the ground-truth shadow coverage at a point (0 lit, 1 in
// full shadow). It uses the exact ellipse model and is shared by every page
// resolution, which guarantees that fine and coarse pages describe the same
// underlying silhouette.
func (w *World) analyticShadow(x, y float64) float64 {
	deep := 0.0
	for _, t := range w.Trees {
		cx, cy, rx, ry := w.Light.ShadowEllipse(t)
		dx := (x - cx) / rx
		dy := (y - cy) / ry
		d := dx*dx + dy*dy
		switch {
		case d < 0.72:
			deep = 1.0
		case d < 1.0 && deep < 0.55:
			deep = 0.55
		}
	}
	return deep
}

// lowModelShadow is the deliberately blurry "missing low-poly" fallback:
// tree blobs are merged into soft radial footprints without the elongated
// ellipse. It always covers the true shadow (superset), so silhouettes stay
// conservative while the high-detail pages stream in.
func (w *World) lowModelShadow(x, y float64) float64 {
	v := 0.0
	for _, t := range w.Trees {
		r := t.Radius * 1.9
		dx := (x - t.X) / r
		dy := (y - t.Y) / r
		d2 := dx*dx + dy*dy
		if d2 < 1.0 {
			s := 0.5 * (1.0 - d2)
			if s > v {
				v = s
			}
		}
	}
	return v
}

// Camera is the view center in world coordinates.
type Camera struct{ X, Y float64 }

// serpentinePath sweeps side to side while drifting down the world.
func serpentinePath(frame int) Camera {
	t := float64(frame) / float64(frameCount-1)
	y := 40 + t*(worldPx-80)
	x := worldPx/2 + math.Sin(t*math.Pi*4)*150
	return Camera{X: x, Y: y}
}

// revisitPath walks a straight corridor to the far end and returns, so pages
// leave the view and are revisited — the case immediate release handles badly.
func revisitPath(frame int) Camera {
	t := float64(frame) / float64(frameCount-1)
	// Corridor sweep with a fast return: two full out-and-back cycles so the
	// camera repeatedly leaves and revisits the same page ranges.
	leg := math.Abs(math.Mod(t*4.0, 2.0) - 1.0) // two 0->1->0 cycles
	x := 40 + leg*(worldPx-80)
	y := worldPx/2 + math.Sin(t*math.Pi*4)*20
	return Camera{X: x, Y: y}
}

// makeTrees builds a deterministic scatter so runs are reproducible.
func makeTrees(rngSeed int64) []Tree {
	rng := newRng(rngSeed)
	trees := make([]Tree, 0, 16)
	for i := 0; i < 15; i++ {
		trees = append(trees, Tree{
			X:      30 + rng.float()*(worldPx-60),
			Y:      30 + rng.float()*(worldPx-60),
			Radius: 9 + rng.float()*11,
		})
	}
	return trees
}
