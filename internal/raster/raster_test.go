package raster

import (
	"math"
	"testing"

	"subpixel/internal/fixed"
)

func fixedPoint(x, y float64) fixed.Point {
	return fixed.Point{X: fixed.FromFloat(x), Y: fixed.FromFloat(y)}
}

func TestRectUsesTopLeftRule(t *testing.T) {
	r := NewRect(
		fixed.FromFloat(2), fixed.FromFloat(3),
		fixed.FromFloat(7), fixed.FromFloat(9),
	)
	tests := []struct {
		name string
		p    fixed.Point
		want bool
	}{
		{name: "top-left inclusive", p: fixedPoint(2, 3), want: true},
		{name: "left edge inclusive", p: fixedPoint(2, 6), want: true},
		{name: "top edge inclusive", p: fixedPoint(5, 3), want: true},
		{name: "right edge exclusive", p: fixedPoint(7, 6), want: false},
		{name: "bottom edge exclusive", p: fixedPoint(5, 9), want: false},
		{name: "inside", p: fixedPoint(5, 6), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.Contains(tt.p); got != tt.want {
				t.Fatalf("Contains(%v) = %v, want %v", tt.p, got, tt.want)
			}
		})
	}
}

func TestFixedPixelCoverage(t *testing.T) {
	r := NewRect(
		fixed.FromFloat(1.5), fixed.FromFloat(1),
		fixed.FromFloat(2.5), fixed.FromFloat(2),
	)
	if got := r.PixelCoverage(1, 1); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("pixel 1 coverage = %v, want 0.5", got)
	}
	if got := r.PixelCoverage(2, 1); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("pixel 2 coverage = %v, want 0.5", got)
	}

	rightAligned := NewRect(
		fixed.FromFloat(1), fixed.FromFloat(1),
		fixed.FromFloat(2), fixed.FromFloat(2),
	)
	if got := rightAligned.PixelCoverage(2, 1); got != 0 {
		t.Fatalf("right-exclusive pixel coverage = %v, want 0", got)
	}
}

func TestSharedTriangleEdgeIsCoveredOnce(t *testing.T) {
	// Diagonal A-C is shared by ABC and ACD. A point exactly on it must be
	// owned by ABC (whose C->A edge is top-left), never by both triangles.
	a := fixedPoint(0, 0)
	b := fixedPoint(4, 0)
	c := fixedPoint(4, 4)
	d := fixedPoint(0, 4)
	abc := NewTriangle(a, b, c)
	acd := NewTriangle(a, c, d)
	p := fixedPoint(2, 2)

	inABC := abc.Contains(p)
	inACD := acd.Contains(p)
	if !inABC {
		t.Fatal("shared diagonal should be owned by the top-left triangle")
	}
	if inACD {
		t.Fatal("shared diagonal must not be double-covered")
	}
}

func TestFloatRectCoverage(t *testing.T) {
	r := FloatRect{MinX: 1.25, MinY: 0.5, MaxX: 2.75, MaxY: 1.5}
	if got := r.PixelCoverage(1, 0); math.Abs(got-0.375) > 1e-12 {
		t.Fatalf("pixel 1 coverage = %v, want 0.375", got)
	}
	if got := r.PixelCoverage(2, 0); math.Abs(got-0.375) > 1e-12 {
		t.Fatalf("pixel 2 coverage = %v, want 0.375", got)
	}
}
