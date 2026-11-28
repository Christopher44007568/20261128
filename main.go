package main

import (
	"fmt"
	"math"
	"os"
)

func sqrt(x float64) float64 { return math.Sqrt(x) }

func main() {
	faces := buildRoof()
	generateTiles(faces)
	if !verify(faces) {
		fmt.Fprintln(os.Stderr, "VERIFICATION FAILED")
		os.Exit(1)
	}
	outputs := []struct {
		path string
		fn   func([]*Face, string) error
	}{
		{"artifacts/01_overview.png", renderOverview},
		{"artifacts/02_valley_zoom.png", renderValleyZoom},
		{"artifacts/03_tile_numbering.png", renderNumbering},
	}
	for _, o := range outputs {
		if err := o.fn(faces, o.path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", o.path)
	}
}

// verify proves the layout invariants on the real (unshrunk) geometry:
//  1. every tile vertex lies inside its roof face polygon;
//  2. every surface sample is covered by at least one tile;
//  3. tiles never overlap beyond the intended headlap (coverage <= 2).
func verify(faces []*Face) bool {
	ok := true
	total, totalCut := 0, 0
	for _, f := range faces {
		outside := 0
		for _, t := range f.Tiles {
			for _, p := range t.Poly {
				if !insideConvex(p, f.Poly, 1e-6) {
					outside++
				}
			}
		}
		min, max := bbox2(f.Poly)
		const step = 0.025
		uncovered, maxCov := 0, 0
		for y := min.Y + step/2; y < max.Y; y += step {
			for x := min.X + step/2; x < max.X; x += step {
				p := Vec2{x, y}
				if !insideConvex(p, f.Poly, 0) {
					continue
				}
				cov := 0
				for _, t := range f.Tiles {
					if insideConvex(p, t.Poly, 0) {
						cov++
					}
				}
				if cov == 0 {
					uncovered++
				}
				if cov > maxCov {
					maxCov = cov
				}
			}
		}
		cut := 0
		for _, t := range f.Tiles {
			if t.Cut {
				cut++
			}
		}
		total += len(f.Tiles)
		totalCut += cut
		status := "OK"
		if outside > 0 || uncovered > 0 || maxCov > 2 {
			status = "FAIL"
			ok = false
		}
		fmt.Printf("%-15s slope %3d%%  tiles %3d (cut %2d)  "+
			"outside %d  uncovered %d  maxlap %d  %s\n",
			f.Name, f.SlopePct(), len(f.Tiles), cut, outside, uncovered, maxCov, status)
	}
	fmt.Printf("total tiles %d, cut edge tiles %d\n", total, totalCut)
	return ok
}
