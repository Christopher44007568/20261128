package svgscene

import (
	"os"
	"testing"
)

func loadExample(t *testing.T) *Scene {
	t.Helper()
	f, err := os.Open("../../examples/scene.svg")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scene, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return scene
}

func TestExampleRendersCoverage(t *testing.T) {
	scene, err := Convert(loadExample(t))
	if err != nil {
		t.Fatal(err)
	}
	for i := range scene.Shapes {
		ps := prepareShape(scene, &scene.Shapes[i], RenderOptions{})
		t.Logf("shape %d %s bounds=%+v fills=%d strokes=%d path=%d",
			i, scene.Shapes[i].Source, ps.bounds, len(ps.fillSubs), len(ps.strokePolys), scene.Shapes[i].Path.SegmentCount())
	}
	im := Render(scene, RenderOptions{SuperSample: 1})
	nonWhite := 0
	for _, c := range im.Pix {
		if c.R < 0.999 || c.G < 0.999 || c.B < 0.999 {
			nonWhite++
		}
	}
	if nonWhite == 0 {
		t.Fatal("rendered image is blank")
	}
}

func TestExampleConversionAndDiff(t *testing.T) {
	scene, err := Convert(loadExample(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(scene.Shapes) != 9 || len(scene.Gradients) != 2 || len(scene.ClipPaths) != 1 || len(scene.Texts) != 1 {
		t.Fatalf("unexpected scene counts: shapes=%d gradients=%d clips=%d texts=%d",
			len(scene.Shapes), len(scene.Gradients), len(scene.ClipPaths), len(scene.Texts))
	}
	report := StructuralDiff(scene)
	if report.Errors {
		t.Fatalf("structural errors:\n%s", report.Markdown())
	}
	if len(report.Findings) != 16 {
		t.Fatalf("findings=%d, want 16\n%s", len(report.Findings), report.Markdown())
	}
	original := RenderOriginal(scene, RenderOptions{SuperSample: 2})
	converted := Render(scene, RenderOptions{SuperSample: 2})
	diff := CompareImages(original, converted, false)
	if diff.Differing != 0 {
		t.Fatalf("original/converted differ at %d pixels", diff.Differing)
	}
}

func TestPixelDiffDetectsChange(t *testing.T) {
	a := NewImage(2, 2, White)
	b := NewImage(2, 2, White)
	b.Set(1, 1, Black)
	report := CompareImages(a, b, false)
	if report.Differing != 1 || report.MaxDelta != 255 {
		t.Fatalf("unexpected diff report: %+v", report)
	}
}
