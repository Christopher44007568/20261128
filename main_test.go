package main

import "testing"

func testFrame(t *testing.T, variant bool) *Frame {
	t.Helper()
	cam := NewCamera(Vec3{6.5, 4.2, 8.5}, Vec3{0, 1.1, -0.4}, Vec3{0, 1, 0}, 50, 0.1, 100)
	return Render(cam, BuildScene(variant), 320, 240)
}

// Channel views must be pixel-aligned: geometry coverage is identical
// regardless of which channel is displayed.
func TestChannelSwitchKeepsCamera(t *testing.T) {
	f := testFrame(t, false)
	depth := View(f, ChDepth)
	normal := View(f, ChNormal)
	mat := View(f, ChMaterial)
	if depth.W != normal.W || depth.H != normal.H || depth.W != mat.W {
		t.Fatal("channel views differ in size")
	}
	// Depth background is exactly the set of pixels no opaque surface hit;
	// sky pixels must always be depth-background (alignment invariant).
	for i := 0; i < f.W*f.H; i++ {
		depthBG := depth.Pix[i] == (Vec3{0, 0, 0})
		if f.PassID[i] == PassSky && !depthBG {
			t.Fatalf("pixel %d: sky pixel has depth", i)
		}
		if f.PassID[i] == PassOpaque && depthBG {
			t.Fatalf("pixel %d: opaque pixel missing depth", i)
		}
	}
}

func TestPassBoundariesExist(t *testing.T) {
	f := testFrame(t, false)
	b := passBoundaries(f)
	count := 0
	for _, on := range b {
		if on {
			count++
		}
	}
	if count == 0 {
		t.Fatal("expected pass boundary pixels")
	}
}

func TestDirtyDetection(t *testing.T) {
	a := testFrame(t, false)
	b := testFrame(t, true)
	mask := DiffMask(a, b, 0.02)
	regions := FindRegions(mask, a.W, a.H, 24)
	if len(regions) == 0 {
		t.Fatal("expected dirty regions after scene perturbation")
	}
	// Self-diff must be clean.
	self := DiffMask(a, a, 0.02)
	for i, m := range self {
		if m {
			t.Fatalf("self-diff dirty at pixel %d", i)
		}
	}
}

func TestGridAndLegends(t *testing.T) {
	f := testFrame(t, false)
	g := Grid(f)
	if g.W < f.W*2 || g.H < f.H*2 {
		t.Fatalf("grid too small: %dx%d", g.W, g.H)
	}
	for _, ch := range []Channel{ChDepth, ChNormal, ChMaterial, ChPass} {
		if Legend(ch, f.W).W != f.W {
			t.Fatalf("legend width mismatch for %s", ch)
		}
	}
}
