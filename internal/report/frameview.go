package report

import (
	"fmt"
	"io"

	"frustumdiag/internal/frustum"
	"frustumdiag/internal/sim"
)

// WriteFrameView renders one frame's screen: ground-truth coverage in green
// and cells lost to naive false culls in red, on a single 16:9 canvas.
func WriteFrameView(w io.Writer, r sim.Result, frame int) error {
	width, height := 960, 540
	p := r.Params
	cam := sim.CameraAt(frame, p.Frames, p)

	truth := make([][]bool, p.GridRows)
	naive := make([][]bool, p.GridRows)
	for i := range truth {
		truth[i] = make([]bool, p.GridCols)
		naive[i] = make([]bool, p.GridCols)
	}

	fr := cam.Frustum()
	for _, obj := range r.Objects {
		rect := frustum.ProjectBox(cam, obj.Box)
		if frustum.ExactIntersects(fr, obj.Box) {
			frustum.Rasterize(rect, p.GridCols, p.GridRows, truth)
		}
		if !frustum.NaiveCenterCulled(fr, obj.Box) {
			frustum.Rasterize(rect, p.GridCols, p.GridRows, naive)
		}
	}

	cellW := float64(width) / float64(p.GridCols)
	cellH := float64(height) / float64(p.GridRows)

	cw := newSVGWriter(w, width, height+40)
	cw.open()
	cw.raw(`<rect width="100%" height="100%" fill="#0d1117"/>`)

	for row := 0; row < p.GridRows; row++ {
		for col := 0; col < p.GridCols; col++ {
			if !truth[row][col] {
				continue
			}
			color := "#3fb950"
			if !naive[row][col] {
				color = "#f85149"
			}
			cw.raw(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.2f" height="%.2f" fill="%s" fill-opacity="0.85"/>`,
				float64(col)*cellW, float64(row)*cellH, cellW+0.5, cellH+0.5, color))
		}
	}

	cw.raw(fmt.Sprintf(`<text x="%d" y="%d" fill="#e6edf3" font-size="16" font-weight="bold" text-anchor="middle">Frame %d screen: green = correctly visible, red = hole from naive false cull</text>`,
		width/2, height+26, frame))
	cw.raw(`</svg>`)
	return cw.err
}

// WorstNaiveFrame returns the frame with the largest naive hole coverage.
func WorstNaiveFrame(r sim.Result) int {
	worst := 0
	peak := -1.0
	for _, f := range r.Frames {
		if f.Naive.HoleCoverage > peak {
			peak = f.Naive.HoleCoverage
			worst = f.Frame
		}
	}
	return worst
}
