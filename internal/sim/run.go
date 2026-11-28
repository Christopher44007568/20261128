package sim

import (
	"frustumdiag/internal/frustum"
	"frustumdiag/internal/geom"
)

// CullerName identifies one of the tested strategies.
const (
	Naive        = "naive-center"
	Conservative = "conservative-aabb"
)

// CullEvent records a single false cull: an object that truly intersects the
// frustum but a strategy removed anyway.
type CullEvent struct {
	Frame      int
	ObjectID   int
	ObjectName string
	Color      string
	Strategy   string
	Plane      string
	Distance   float64 // signed distance of the violating box corner
	Rect       frustum.ScreenRect
}

// FrameRecord holds the four overlaid metrics for one frame for a strategy.
type FrameRecord struct {
	Frame         int
	Candidates    int
	GroundVisible int
	Kept          int
	FalseCulled   int
	TrueCulled    int
	Coverage      float64 // screen coverage of the kept objects
	TruthCoverage float64 // screen coverage of the truly visible objects
	HoleCoverage  float64 // coverage lost to false culls
	Naive         Metrics
	Conservative  Metrics
}

// Metrics is the per-strategy slice of a frame.
type Metrics struct {
	Kept         int
	FalseCulled  int
	Coverage     float64
	HoleCoverage float64
	BoundaryKept int
	ExtraKept    int // conservative only: kept but outside the exact frustum (guard-band slack)
}

// Result bundles everything the report layer needs.
type Result struct {
	Params  Params
	Objects []Object
	Path    []PathPoint
	Frames  []FrameRecord
	Events  []CullEvent
	// Cell[frame][objectID] records the naive outcome:
	// '.' outside the frustum, '#' visible and kept, '!' falsely culled.
	Cell [][]rune
}

// Run drives the full deterministic simulation.
func Run(objects []Object, p Params) Result {
	path := CameraPath(p.Frames, p)
	frames := make([]FrameRecord, 0, p.Frames)
	var events []CullEvent
	cell := make([][]rune, p.Frames)

	for t := 0; t < p.Frames; t++ {
		cam := CameraAt(t, p.Frames, p)
		fr := cam.Frustum()

		naiveGrid := newGrid(p.GridCols, p.GridRows)
		consGrid := newGrid(p.GridCols, p.GridRows)
		truthGrid := newGrid(p.GridCols, p.GridRows)

		rec := FrameRecord{Frame: t, Candidates: len(objects)}
		cell[t] = make([]rune, len(objects))
		for id := range cell[t] {
			cell[t][id] = '.'
		}

		for _, obj := range objects {
			trulyVisible := frustum.ExactIntersects(fr, obj.Box)
			rect := frustum.ProjectBox(cam, obj.Box)
			if trulyVisible {
				rec.GroundVisible++
				frustum.Rasterize(rect, p.GridCols, p.GridRows, truthGrid)
			}

			naiveCulled := frustum.NaiveCenterCulled(fr, obj.Box)
			consCulled := frustum.ConservativeAABBCulled(fr, obj.Box, p.GuardMargin)

			if !naiveCulled {
				rec.Naive.Kept++
				frustum.Rasterize(rect, p.GridCols, p.GridRows, naiveGrid)
				if trulyVisible {
					cell[t][obj.ID] = '#'
				}
			} else if trulyVisible {
				rec.Naive.FalseCulled++
				cell[t][obj.ID] = '!'
				events = append(events, classify(fr, t, obj, Naive, rect))
			}

			if !consCulled {
				rec.Conservative.Kept++
				rec.Conservative.BoundaryKept += boundaryFlag(fr, obj.Box)
				frustum.Rasterize(rect, p.GridCols, p.GridRows, consGrid)
			} else if trulyVisible {
				rec.Conservative.FalseCulled++
				events = append(events, classify(fr, t, obj, Conservative, rect))
			}
		}

		rec.Kept = rec.Conservative.Kept
		rec.FalseCulled = rec.Conservative.FalseCulled
		rec.Naive.Coverage = frustum.CoverageFraction(naiveGrid)
		rec.Conservative.Coverage = frustum.CoverageFraction(consGrid)
		rec.TruthCoverage = frustum.CoverageFraction(truthGrid)
		rec.Naive.HoleCoverage = holeFraction(truthGrid, naiveGrid, p)
		rec.Conservative.HoleCoverage = holeFraction(truthGrid, consGrid, p)
		rec.Coverage = rec.Conservative.Coverage
		rec.HoleCoverage = rec.Conservative.HoleCoverage
		rec.TrueCulled = rec.Candidates - rec.GroundVisible
		rec.Conservative.ExtraKept = rec.Conservative.Kept - rec.GroundVisible

		frames = append(frames, rec)
	}

	return Result{Params: p, Objects: objects, Path: path, Frames: frames, Events: events, Cell: cell}
}

func newGrid(cols, rows int) [][]bool {
	grid := make([][]bool, rows)
	for r := range grid {
		grid[r] = make([]bool, cols)
	}
	return grid
}

// holeFraction counts truth-visible cells missing from the strategy grid.
func holeFraction(truth, kept [][]bool, p Params) float64 {
	missing := 0
	total := 0
	for r := 0; r < p.GridRows; r++ {
		for c := 0; c < p.GridCols; c++ {
			if truth[r][c] {
				total++
				if !kept[r][c] {
					missing++
				}
			}
		}
	}
	if total == 0 {
		return 0
	}
	return float64(missing) / float64(p.GridCols*p.GridRows)
}

// boundaryFlag is 1 when the box sits within the guard band of any plane,
// i.e. it is retained precisely because the conservative rule is cautious.
func boundaryFlag(fr geom.Frustum, box geom.AABB) int {
	center := box.Center()
	for _, plane := range fr.Planes {
		if plane.SignedDistance(center) < 1.5 {
			return 1
		}
	}
	return 0
}

var planeNames = [6]string{"near", "far", "left", "right", "bottom", "top"}

func classify(fr geom.Frustum, frame int, obj Object, strategy string, rect frustum.ScreenRect) CullEvent {
	worst := 0
	worstDist := 1e18
	center := obj.Box.Center()
	for i, plane := range fr.Planes {
		d := plane.SignedDistance(center)
		if d < worstDist {
			worstDist = d
			worst = i
		}
	}
	return CullEvent{
		Frame:      frame,
		ObjectID:   obj.ID,
		ObjectName: obj.Name,
		Color:      obj.Color,
		Strategy:   strategy,
		Plane:      planeNames[worst],
		Distance:   worstDist,
		Rect:       rect,
	}
}
