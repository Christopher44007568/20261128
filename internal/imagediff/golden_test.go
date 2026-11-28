package imagediff

import (
	"path/filepath"
	"testing"
)

func TestGoldenStoreAndLoad(t *testing.T) {
	base := solid(96, 48, [3]uint8{12, 34, 56})
	g := NewGolden("roundtrip", base, 0, 16)
	dir := filepath.Join(t.TempDir(), "golden")
	if err := g.Store(dir); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadGolden(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Levels) != len(g.Levels) || loaded.Name != "roundtrip" {
		t.Fatalf("loaded golden mismatch: levels %d vs %d",
			len(loaded.Levels), len(g.Levels))
	}
	for i, lv := range loaded.Levels {
		want := g.Levels[i].Bounds()
		if lv.Bounds() != want {
			t.Fatalf("level %d bounds = %v, want %v", i, lv.Bounds(), want)
		}
		r, gg, b := pixel(lv, 0, 0)
		if r != 12 || gg != 34 || b != 56 {
			t.Fatalf("level %d pixel changed: (%d,%d,%d)", i, r, gg, b)
		}
	}
}

func TestSizeMismatchIsReported(t *testing.T) {
	ref := solid(64, 64, [3]uint8{10, 10, 10})
	cur := solid(48, 64, [3]uint8{20, 20, 20})
	g := NewGolden("size", ref, 0, 16)
	rep, err := Compare(g, cur, DefaultConfig(), t.TempDir(), "g", "c")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.SizeMismatch {
		t.Fatal("width difference must set SizeMismatch")
	}
	if rep.OverallPass {
		t.Fatal("size mismatch must fail the overall verdict")
	}
}

func TestRegionsAreConnectedComponents(t *testing.T) {
	golden := solid(80, 40, [3]uint8{0, 0, 0})
	current := solid(80, 40, [3]uint8{0, 0, 0})
	for _, block := range [][4]int{{4, 4, 10, 10}, {60, 20, 70, 34}} {
		for y := block[1]; y < block[3]; y++ {
			for x := block[0]; x < block[2]; x++ {
				i := current.PixOffset(x, y)
				current.Pix[i], current.Pix[i+1], current.Pix[i+2] = 230, 230, 230
			}
		}
	}
	buf := classify(golden, current, DefaultThresholds())
	regions := labelRegions(buf, 0)
	if len(regions) != 2 {
		t.Fatalf("regions = %d, want 2 separated components", len(regions))
	}
	if regions[0].Pixels < regions[1].Pixels {
		t.Fatal("regions must be ordered largest first")
	}
}
