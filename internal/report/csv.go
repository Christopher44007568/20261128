package report

import (
	"encoding/csv"
	"io"
	"strconv"

	"frustumdiag/internal/sim"
)

// WriteTimeSeries writes one row per frame with the four overlaid metrics for
// both strategies so they can be plotted on a single shared frame axis.
func WriteTimeSeries(w io.Writer, r sim.Result) error {
	cw := csv.NewWriter(w)
	header := []string{
		"frame", "candidates", "ground_truth_visible",
		"naive_kept", "naive_false_culled", "naive_coverage", "naive_hole_coverage",
		"conservative_kept", "conservative_false_culled", "conservative_coverage",
		"conservative_extra_kept", "conservative_hole_coverage", "truth_coverage", "conservative_boundary_kept",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, f := range r.Frames {
		row := []string{
			strconv.Itoa(f.Frame),
			strconv.Itoa(f.Candidates),
			strconv.Itoa(f.GroundVisible),
			strconv.Itoa(f.Naive.Kept),
			strconv.Itoa(f.Naive.FalseCulled),
			num(f.Naive.Coverage),
			num(f.Naive.HoleCoverage),
			strconv.Itoa(f.Conservative.Kept),
			strconv.Itoa(f.Conservative.FalseCulled),
			num(f.Conservative.Coverage),
			strconv.Itoa(f.Conservative.ExtraKept),
			num(f.Conservative.HoleCoverage),
			num(f.TruthCoverage),
			strconv.Itoa(f.Conservative.BoundaryKept),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteErrors writes one row per false-cull event with the violating plane
// and the screen rectangle the object would have occupied.
func WriteErrors(w io.Writer, r sim.Result) error {
	cw := csv.NewWriter(w)
	header := []string{
		"frame", "strategy", "object_id", "object_name", "violating_plane",
		"center_signed_distance", "screen_x0", "screen_y0", "screen_x1", "screen_y1",
	}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, e := range r.Events {
		row := []string{
			strconv.Itoa(e.Frame),
			e.Strategy,
			strconv.Itoa(e.ObjectID),
			e.ObjectName,
			e.Plane,
			num(e.Distance),
			num(e.Rect.X0),
			num(e.Rect.Y0),
			num(e.Rect.X1),
			num(e.Rect.Y1),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func num(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}

// WriteObjectSummary aggregates false culls per object for quick triage.
func WriteObjectSummary(w io.Writer, r sim.Result) error {
	counts := map[int]int{}
	first := map[int]int{}
	last := map[int]int{}
	for _, e := range r.Events {
		if counts[e.ObjectID] == 0 {
			first[e.ObjectID] = e.Frame
		}
		counts[e.ObjectID]++
		last[e.ObjectID] = e.Frame
	}
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"object_id", "object_name", "false_cull_frames", "first_frame", "last_frame"}); err != nil {
		return err
	}
	for _, obj := range r.Objects {
		if counts[obj.ID] == 0 {
			continue
		}
		if err := cw.Write([]string{
			strconv.Itoa(obj.ID),
			obj.Name,
			strconv.Itoa(counts[obj.ID]),
			strconv.Itoa(first[obj.ID]),
			strconv.Itoa(last[obj.ID]),
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
