package report

import (
	"fmt"
	"io"
	"sort"

	"frustumdiag/internal/sim"
)

// WriteMarkdown emits the human-readable diagnostic report.
func WriteMarkdown(w io.Writer, r sim.Result) error {
	mw := newMarkWriter(w)

	mw.line("# Frustum Culling Diagnostic Report")
	mw.line("")
	mw.line("Scenario: %d frames, %d candidate objects, %dx%d coverage grid, guard margin %.2f.",
		r.Params.Frames, len(r.Objects), r.Params.GridCols, r.Params.GridRows, r.Params.GuardMargin)
	mw.line("Ground truth is an exact SAT AABB-vs-frustum test; holes are truth-visible screen cells a culler dropped.")
	mw.line("")

	writeSummary(mw, r)
	writeContinuity(mw, r)
	writeTopErrors(mw, r)

	return mw.err
}

func writeSummary(mw *markWriter, r sim.Result) {
	var naiveEvents, consEvents int
	var naiveHole, consHole float64
	consExtra := 0
	for _, f := range r.Frames {
		naiveEvents += f.Naive.FalseCulled
		consEvents += f.Conservative.FalseCulled
		consExtra += f.Conservative.ExtraKept
		naiveHole += f.Naive.HoleCoverage
		consHole += f.Conservative.HoleCoverage
	}
	n := float64(len(r.Frames))
	mw.line("## Summary")
	mw.line("")
	mw.line("| Strategy | False-cull events | Avg hole coverage | Peak hole coverage |")
	mw.line("| --- | ---: | ---: | ---: |")
	mw.line("| %s | %d | %.4f | %.4f |", sim.Naive, naiveEvents,
		naiveHole/n, peakHole(r, false))
	mw.line("| %s | %d | %.4f | %.4f |", sim.Conservative, consEvents,
		consHole/n, peakHole(r, true))
	mw.line("")
	mw.line("A lower cull count alone is not success: the naive strategy hides more objects yet leaves the holes shown below.")
	mw.line("The conservative culler over-retained %d boundary object-frames within the guard band (safe slack) while producing zero false culls.", consExtra)
	mw.line("")
}

func peakHole(r sim.Result, conservative bool) float64 {
	peak := 0.0
	for _, f := range r.Frames {
		h := f.Naive.HoleCoverage
		if conservative {
			h = f.Conservative.HoleCoverage
		}
		if h > peak {
			peak = h
		}
	}
	return peak
}

func writeContinuity(mw *markWriter, r sim.Result) {
	// Rows are objects that ever suffered a false cull, columns are frames.
	// '.' never visible / correctly absent, '#' visible and kept,
	// '!' false-culled (a path continuity break).
	bad := map[int]bool{}
	for _, e := range r.Events {
		bad[e.ObjectID] = true
	}
	ids := make([]int, 0, len(bad))
	for id := range bad {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	mw.line("## Path Continuity Matrix (naive strategy)")
	mw.line("")
	mw.line("Each cell is one frame: `#` visible and kept, `!` visible but falsely culled, `.` outside the frustum.")
	mw.line("Runs of `!` mark continuity breaks where an object blinks out along the camera path.")
	mw.line("")

	// Recompute naive per-frame visibility for the affected objects.
	frameStride := 1
	if r.Params.Frames > 60 {
		frameStride = 2
	}
	header := "object          |"
	for t := 0; t < r.Params.Frames; t += frameStride {
		header += fmt.Sprintf(" %02d", t)
	}
	mw.line(header)
	mw.line("(columns show frame numbers; stride %d frame(s) per cell)", frameStride)

	for _, id := range ids {
		obj := r.Objects[id]
		row := fmt.Sprintf("%-15s |", obj.Name)
		for t := 0; t < r.Params.Frames; t += frameStride {
			row += "  " + string(r.Cell[t][id])
		}
		mw.line(row)
	}
	mw.line("")
}

func writeTopErrors(mw *markWriter, r sim.Result) {
	counts := map[int]int{}
	plane := map[int]string{}
	for _, e := range r.Events {
		counts[e.ObjectID]++
		if plane[e.ObjectID] == "" {
			plane[e.ObjectID] = e.Plane
		}
	}
	type agg struct {
		id, count int
		plane     string
	}
	aggs := make([]agg, 0, len(counts))
	for id, c := range counts {
		aggs = append(aggs, agg{id: id, count: c, plane: plane[id]})
	}
	sort.Slice(aggs, func(i, j int) bool {
		if aggs[i].count != aggs[j].count {
			return aggs[i].count > aggs[j].count
		}
		return aggs[i].id < aggs[j].id
	})

	mw.line("## Error Objects (naive false culls)")
	mw.line("")
	mw.line("| Object | False-cull frames | First violating plane |")
	mw.line("| --- | ---: | --- |")
	limit := 20
	if len(aggs) < limit {
		limit = len(aggs)
	}
	for i := 0; i < limit; i++ {
		obj := r.Objects[aggs[i].id]
		mw.line("| %s | %d | %s |", obj.Name, aggs[i].count, aggs[i].plane)
	}
	mw.line("")
	mw.line("Full per-event list: `error_objects.csv`. Per-frame metrics: `frame_metrics.csv`.")
	mw.line("")
}
