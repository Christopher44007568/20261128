package road

import (
	"fmt"
	"io"
	"math"
)

// WriteCrossSectionSVG draws the tilted cross-section at the given station.
// The view looks along the travel direction: horizontal axis is the banked
// lateral axis, vertical axis the banked up axis. Shoulder slopes, the crown
// and the slab thickness are all visible.
func WriteCrossSectionSVG(w io.Writer, mesh *RoadMesh, station int) error {
	f := mesh.Frames[station]
	bank := mesh.Bank[station]
	rAxis := f.R.Rotate(f.T, bank)
	uAxis := f.U.Rotate(f.T, bank)

	type p2 struct{ x, y float64 }
	top := make([]p2, len(mesh.Profile))
	bottom := make([]p2, len(mesh.Profile))
	for i, p := range mesh.Profile {
		world := f.Pos.Add(rAxis.Scale(p.Offset)).Add(uAxis.Scale(p.Rise))
		top[i] = p2{world.Dot(rAxis), world.Dot(uAxis)}
		base := world.Sub(f.U.Scale(mesh.Thickness))
		bottom[i] = p2{base.Dot(rAxis), base.Dot(uAxis)}
	}

	minX, maxX := top[0].x, top[len(top)-1].x
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, p := range append(top, bottom...) {
		minY = math.Min(minY, p.y)
		maxY = math.Max(maxY, p.y)
	}
	const margin = 40
	const scale = 6 // pixels per meter
	width := (maxX-minX)*scale + 2*margin
	height := (maxY-minY)*scale + 2*margin
	sx := func(x float64) float64 { return margin + (x-minX)*scale }
	sy := func(y float64) float64 { return height - margin - (y-minY)*scale }

	fmt.Fprintf(w, "<svg xmlns='http://www.w3.org/2000/svg' width='%.0f' height='%.0f'>\n", width, height)
	fmt.Fprintf(w, "<rect width='100%%' height='100%%' fill='white'/>\n")
	poly := ""
	for _, p := range top {
		poly += fmt.Sprintf("%.1f,%.1f ", sx(p.x), sy(p.y))
	}
	for i := len(bottom) - 1; i >= 0; i-- {
		poly += fmt.Sprintf("%.1f,%.1f ", sx(bottom[i].x), sy(bottom[i].y))
	}
	fmt.Fprintf(w, "<polygon points='%s' fill='#d8d8d8' stroke='#222' stroke-width='2'/>\n", poly)
	for _, p := range mesh.Profile {
		world := f.Pos.Add(rAxis.Scale(p.Offset)).Add(uAxis.Scale(p.Rise))
		px, py := sx(world.Dot(rAxis)), sy(world.Dot(uAxis))
		fmt.Fprintf(w, "<circle cx='%.1f' cy='%.1f' r='3' fill='#b03030'/>\n", px, py)
		fmt.Fprintf(w, "<text x='%.1f' y='%.1f' font-size='11' fill='#333'>%s</text>\n",
			px+5, py-5, p.Name)
	}
	fmt.Fprintf(w, "<text x='%.1f' y='20' font-size='14' fill='#111'>station %d  bank=%.2f deg</text>\n",
		float64(margin), station, deg(bank))
	fmt.Fprint(w, "</svg>\n")
	return nil
}

// WritePlanSVG draws a top-down plan view of the centerline and both road edges.
func WritePlanSVG(w io.Writer, mesh *RoadMesh) error {
	n := len(mesh.Frames)
	m := len(mesh.Profile)
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, ring := range mesh.Top {
		for _, p := range ring {
			minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
			minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
		}
	}
	const margin = 40
	const scale = 4
	width := (maxX-minX)*scale + 2*margin
	height := (maxY-minY)*scale + 2*margin
	sx := func(x float64) float64 { return margin + (x-minX)*scale }
	sy := func(y float64) float64 { return height - margin - (y-minY)*scale }

	fmt.Fprintf(w, "<svg xmlns='http://www.w3.org/2000/svg' width='%.0f' height='%.0f'>\n", width, height)
	fmt.Fprint(w, "<rect width='100%' height='100%' fill='white'/>\n")

	edgePath := func(j int) string {
		s := ""
		for i := 0; i < n; i++ {
			p := mesh.Top[i][j]
			cmd := "M"
			if i > 0 {
				cmd = "L"
			}
			s += fmt.Sprintf("%s%.1f,%.1f ", cmd, sx(p.X), sy(p.Y))
		}
		if mesh.Closed {
			s += "Z"
		}
		return s
	}
	fmt.Fprintf(w, "<path d='%s' fill='none' stroke='#888' stroke-width='2'/>\n", edgePath(0))
	fmt.Fprintf(w, "<path d='%s' fill='none' stroke='#888' stroke-width='2'/>\n", edgePath(m-1))

	center := ""
	for i, fr := range mesh.Frames {
		cmd := "M"
		if i > 0 {
			cmd = "L"
		}
		center += fmt.Sprintf("%s%.1f,%.1f ", cmd, sx(fr.Pos.X), sy(fr.Pos.Y))
	}
	if mesh.Closed {
		center += "Z"
	}
	fmt.Fprintf(w, "<path d='%s' fill='none' stroke='#b03030' stroke-width='1.5' stroke-dasharray='6 4'/>\n", center)
	fmt.Fprint(w, "</svg>\n")
	return nil
}
