package svgscene

import (
	"math"
	"strings"
	"testing"
)

func closeTo(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestTransformComposition(t *testing.T) {
	m, err := parseTransform("translate(10,20) scale(2)")
	if err != nil {
		t.Fatal(err)
	}
	p := m.Apply(Point{1, 1})
	if !closeTo(p.X, 12, 1e-9) || !closeTo(p.Y, 22, 1e-9) {
		t.Fatalf("got %+v, want (12,22)", p)
	}
}

func TestViewBoxModes(t *testing.T) {
	vb := Rect{X: 0, Y: 0, Width: 100, Height: 50}
	meet := ComputeViewBoxMatrix(vb, 200, 200, "xMidYMid meet")
	p := meet.Apply(Point{0, 0})
	if !closeTo(p.X, 0, 1e-9) || !closeTo(p.Y, 50, 1e-9) {
		t.Fatalf("meet origin = %+v, want (0,50)", p)
	}
	p = meet.Apply(Point{100, 50})
	if !closeTo(p.X, 200, 1e-9) || !closeTo(p.Y, 150, 1e-9) {
		t.Fatalf("meet far corner = %+v, want (200,150)", p)
	}

	none := ComputeViewBoxMatrix(vb, 200, 200, "none")
	p = none.Apply(Point{10, 10})
	if !closeTo(p.X, 20, 1e-9) || !closeTo(p.Y, 40, 1e-9) {
		t.Fatalf("none mapping = %+v, want (20,40)", p)
	}
}

func TestArcFlattenAndAffineTransform(t *testing.T) {
	path, err := ParsePath("M0 0 A10 10 0 0 1 20 0")
	if err != nil {
		t.Fatal(err)
	}
	subs := path.Flatten(0.05)
	if len(subs) != 1 || len(subs[0].Points) < 4 {
		t.Fatalf("unexpected arc flattening: %+v", subs)
	}
	b := path.Bounds()
	if b.Width < 19.9 || b.Height < 9.9 {
		t.Fatalf("arc bounds = %+v", b)
	}
	transformed := path.Transform(Scale(2, 3))
	for _, seg := range transformed.Segments {
		if seg.Op == "A" {
			t.Fatal("affine transformation did not expand arc")
		}
	}
}

func TestStrokeWidthUsesUserUnits(t *testing.T) {
	polys := buildStrokePolygons([]Subpath{{
		Points: []Point{{0, 0}, {10, 0}},
	}}, StrokeStyle{Width: 1, LineCap: "butt", LineJoin: "miter", MiterLimit: 4}, Scale(4, 4))
	if len(polys) != 1 {
		t.Fatalf("stroke polygons = %d", len(polys))
	}
	if !closeTo(polys[0].Bounds.Height, 4, 1e-9) {
		t.Fatalf("stroke device height = %.3f, want 4", polys[0].Bounds.Height)
	}
}

func TestObjectBoundingBoxGradient(t *testing.T) {
	scene := &Scene{Gradients: map[string]*Gradient{
		"g": {
			ID: "g", Units: "objectBoundingBox", Spread: "pad", Transform: Identity,
			X2: 1, Stops: []GradientStop{
				{Offset: 0, Color: Color{1, 0, 0, 1}},
				{Offset: 1, Color: Color{0, 0, 1, 1}},
			},
		},
	}}
	sh := Shape{LocalBounds: Rect{X: 10, Y: 20, Width: 100, Height: 50}}
	c0 := gradientColor(scene, &sh, Identity, Paint{Type: "gradient", Gradient: "g"}, Point{10, 30})
	c1 := gradientColor(scene, &sh, Identity, Paint{Type: "gradient", Gradient: "g"}, Point{110, 30})
	if c0.R < 0.99 || c0.B > 0.01 {
		t.Fatalf("left stop = %+v", c0)
	}
	if c1.B < 0.99 || c1.R > 0.01 {
		t.Fatalf("right stop = %+v", c1)
	}
}

func TestClipMaskAndTextPlaceholder(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10">
	  <defs><clipPath id="c" clipPathUnits="userSpaceOnUse"><rect x="0" y="0" width="5" height="10"/></clipPath></defs>
	  <rect x="0" y="0" width="10" height="10" fill="#000" clip-path="url(#c)"/>
	  <text x="2" y="8" font-size="3">hi</text>
	</svg>`
	scene, err := Parse(strings.NewReader(svg))
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Texts) != 1 || scene.Texts[0].Value != "hi" {
		t.Fatalf("text declarations = %+v", scene.Texts)
	}
	im := Render(scene, RenderOptions{SuperSample: 4})
	if im.At(2, 5).R > 0.1 {
		t.Fatalf("inside clip is not black: %+v", im.At(2, 5))
	}
	if im.At(8, 5).R < 0.99 {
		t.Fatalf("outside clip was painted: %+v", im.At(8, 5))
	}
}
