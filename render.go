package main

import (
	"fmt"
	"image/color"
	"math"
	"sort"
)

var (
	colBg     = rgb(233, 229, 218)
	colHeader = rgb(42, 47, 61)
	colWhite  = rgb(240, 240, 240)
	colDark   = rgb(51, 51, 51)
	colRidge  = rgb(138, 90, 40)
	colValley = rgb(192, 48, 48)
)

// Camera is an orthographic view. dir points from the origin to the viewer.
type Camera struct{ right, up, dir Vec3 }

func newCamera(azDeg, elDeg float64) Camera {
	az, el := azDeg*math.Pi/180, elDeg*math.Pi/180
	dir := Vec3{math.Sin(az) * math.Cos(el), math.Cos(az) * math.Cos(el), math.Sin(el)}
	right := Vec3{dir.Y, -dir.X, 0}.Norm()
	up := right.Cross(dir).Norm()
	return Camera{right, up, dir}
}

func (cam Camera) Project(p Vec3) Pt { return Pt{p.Dot(cam.right), -p.Dot(cam.up)} }

// viewFit maps projected world units into a canvas rectangle.
type viewFit struct {
	cam           Camera
	scale, ox, oy float64
}

func fitView(cam Camera, pts []Vec3, x0, y0, x1, y1 float64) viewFit {
	p0 := cam.Project(pts[0])
	minX, maxX, minY, maxY := p0.X, p0.X, p0.Y, p0.Y
	for _, w := range pts[1:] {
		p := cam.Project(w)
		minX, maxX = math.Min(minX, p.X), math.Max(maxX, p.X)
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	sx := (x1 - x0) / (maxX - minX)
	sy := (y1 - y0) / (maxY - minY)
	s := math.Min(sx, sy)
	ox := x0 + ((x1-x0)-s*(maxX-minX))/2 - s*minX
	oy := y0 + ((y1-y0)-s*(maxY-minY))/2 - s*minY
	return viewFit{cam, s, ox, oy}
}

func (vf viewFit) Map(w Vec3) Pt {
	p := vf.cam.Project(w)
	return Pt{vf.ox + vf.scale*p.X, vf.oy + vf.scale*p.Y}
}

// shrink scales a UV polygon toward its centroid; purely visual tile gap.
func shrink(poly []Vec2, k float64) []Vec2 {
	c := polyCentroid(poly)
	out := make([]Vec2, len(poly))
	for i, p := range poly {
		out[i] = Vec2{c.X + (p.X-c.X)*k, c.Y + (p.Y-c.Y)*k}
	}
	return out
}

type drawTile struct {
	pts   []Pt
	depth float64
	fill  color.RGBA
	line  color.RGBA
	tile  *Tile
}

func collectTiles(faces []*Face, vf viewFit) []drawTile {
	var out []drawTile
	for _, f := range faces {
		for _, t := range f.Tiles {
			vis := shrink(t.Poly, 0.88)
			dt := drawTile{
				fill: rgb(f.Fill[0], f.Fill[1], f.Fill[2]),
				line: rgb(f.Line[0], f.Line[1], f.Line[2]),
				tile: t,
			}
			for _, q := range vis {
				w := f.ToWorld(q)
				dt.pts = append(dt.pts, vf.Map(w))
				dt.depth += w.Dot(vf.cam.dir)
			}
			dt.depth /= float64(len(vis))
			out = append(out, dt)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].depth < out[j].depth })
	return out
}

func drawPolyOutline(c *Canvas, pts []Pt, col color.RGBA) {
	for i := range pts {
		a, b := pts[i], pts[(i+1)%len(pts)]
		c.Line(int(a.X+0.5), int(a.Y+0.5), int(b.X+0.5), int(b.Y+0.5), col)
	}
}

func drawTiles(c *Canvas, tiles []drawTile) {
	for _, dt := range tiles {
		c.FillPoly(dt.pts, dt.fill)
		drawPolyOutline(c, dt.pts, dt.line)
	}
}

func drawEdgeLines(c *Canvas, vf viewFit, wRidge, wValley float64) {
	for _, seg := range [][2]Vec3{ridgeMain, ridgeWing} {
		c.ThickLine(vf.Map(seg[0]), vf.Map(seg[1]), wRidge, colRidge)
	}
	for _, seg := range [][2]Vec3{valleyL, valleyR} {
		c.ThickLine(vf.Map(seg[0]), vf.Map(seg[1]), wValley, colValley)
	}
}

func header(c *Canvas, title string) {
	c.Rect(0, 0, c.W, 46, colHeader)
	c.Text(16, 16, 2, title, colWhite)
}

func legend(c *Canvas, lines []string) {
	y := c.H - 16 - len(lines)*18
	for i, s := range lines {
		c.Text(16, y+i*18, 2, s, colDark)
	}
}

func renderOverview(faces []*Face, path string) error {
	c := NewCanvas(1100, 760, colBg)
	cam := newCamera(10, 55)
	var corners []Vec3
	for _, f := range faces {
		for _, q := range f.Poly {
			corners = append(corners, f.ToWorld(q))
		}
	}
	vf := fitView(cam, corners, 30, 60, 1070, 690)
	tiles := collectTiles(faces, vf)
	drawTiles(c, tiles)
	drawEdgeLines(c, vf, 5, 4)
	// slope direction arrows + face labels
	for _, f := range faces {
		ct := polyCentroid(f.Poly)
		a := vf.Map(f.ToWorld(Vec2{ct.X, ct.Y + 0.5}))
		b := vf.Map(f.ToWorld(Vec2{ct.X, ct.Y - 0.5}))
		c.ThickLine(a, b, 3, colRidge)
		c.Disc(b.X, b.Y, 4, colRidge)
		p := vf.Map(f.ToWorld(ct))
		name := f.Name
		if i := indexByte(name); i >= 0 {
			name = name[:i]
		}
		c.TextCenter(int(p.X), int(p.Y)-7, 2, name, colWhite)
	}
	header(c, "PROGRAM ROOF TILES - CROSS GABLE OVERVIEW")
	legend(c, []string{
		"BROWN RIDGE",
		"RED VALLEY",
		"FACE HUE PER SLOPE",
		"EDGE TILES CLIPPED, NEVER SCALED",
	})
	return c.SavePNG(path)
}

func indexByte(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			return i
		}
	}
	return -1
}

func renderValleyZoom(faces []*Face, path string) error {
	c := NewCanvas(1100, 820, colBg)
	cam := newCamera(10, 48)
	var box []Vec3
	for _, x := range []float64{-1.5, 1.5} {
		for _, y := range []float64{-0.3, 2.5} {
			for _, z := range []float64{0, 1.8} {
				box = append(box, Vec3{x, y, z})
			}
		}
	}
	vf := fitView(cam, box, 20, 55, 1080, 720)
	tiles := collectTiles(faces, vf)
	drawTiles(c, tiles)
	drawEdgeLines(c, vf, 6, 5)
	c.Disc(vf.Map(valleyL[1]).X, vf.Map(valleyL[1]).Y, 5, colDark)
	// label the clipped edge tiles that sit right at a valley line
	var placed []Pt
	for _, dt := range tiles {
		t := dt.tile
		if !t.Cut {
			continue
		}
		ctr := t.Face.ToWorld(polyCentroid(t.Poly))
		nearValley := distToSegment(ctr, valleyL) < 0.42 ||
			distToSegment(ctr, valleyR) < 0.42
		if !nearValley {
			continue
		}
		p := vf.Map(ctr)
		if p.X < 40 || p.X > 1060 || p.Y < 60 || p.Y > 700 {
			continue
		}
		clash := false
		for _, q := range placed {
			if math.Hypot(p.X-q.X, p.Y-q.Y) < 44 {
				clash = true
				break
			}
		}
		if clash {
			continue
		}
		placed = append(placed, p)
		c.TextCenter(int(p.X), int(p.Y)-5, 2, fmt.Sprintf("%d", t.ID), colDark)
	}
	header(c, "VALLEY JUNCTION MAGNIFIED - CLIPPED EDGE TILES")
	legend(c, []string{
		"RED LINES VALLEYS",
		"BROWN RIDGES",
		"NUMBERS EDGE TILE ID",
		"TILES STOP AT THE VALLEY, NO OVERLAP",
	})
	return c.SavePNG(path)
}
