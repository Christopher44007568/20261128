package main

import (
	"fmt"
	"testing"
)

func TestDbg(t *testing.T) {
	faces := buildRoof()
	generateTiles(faces)
	f := faces[1]
	fmt.Println("poly:", f.Poly)
	min, max := bbox2(f.Poly)
	const step = 0.025
	n := 0
	for y := min.Y + step/2; y < max.Y; y += step {
		for x := min.X + step/2; x < max.X; x += step {
			p := Vec2{x, y}
			if !insideConvex(p, f.Poly, 0) {
				continue
			}
			cov := 0
			for _, tl := range f.Tiles {
				if insideConvex(p, tl.Poly, 0) {
					cov++
				}
			}
			if cov == 0 && n < 12 {
				fmt.Printf("uncovered u=%.4f v=%.4f\n", x, y)
				n++
			}
		}
	}
	for _, tl := range f.Tiles {
		if tl.Row == 0 && tl.Col >= -4 {
			fmt.Printf("R%d C%d area=%.6f poly=%v\n", tl.Row, tl.Col, polyArea(tl.Poly), tl.Poly)
		}
	}
}
