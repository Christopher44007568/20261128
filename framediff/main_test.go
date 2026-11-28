package main

import (
	"path/filepath"
	"testing"
)

// Repeated renders of the same scene must produce identical hashes.
func TestDeterministicHash(t *testing.T) {
	scene := DefaultScene()
	first := PixelHash(Render(scene).Img.Pix)
	for i := 0; i < 5; i++ {
		if got := PixelHash(Render(scene).Img.Pix); got != first {
			t.Fatalf("render %d diverged: %s != %s", i, got, first)
		}
	}
}

// A camera change must alter the pixel hash.
func TestCameraChangeAltersHash(t *testing.T) {
	a := DefaultScene()
	b := DefaultScene()
	b.Camera.Eye.X += 0.5
	ha := PixelHash(Render(a).Img.Pix)
	hb := PixelHash(Render(b).Img.Pix)
	if ha == hb {
		t.Fatal("camera change did not alter pixel hash")
	}
}

// Changing one instance's material must change pixels, and every changed
// pixel must stay inside that instance's coverage in either frame.
func TestMaterialChangeAffectsOwnedRegion(t *testing.T) {
	base := DefaultScene()
	frameA := Render(base)
	changed := DefaultScene()
	for i := range changed.Materials {
		if changed.Materials[i].Name == "blue" {
			changed.Materials[i].Color = [3]int{200, 40, 200}
		}
	}
	frameB := Render(changed)
	if PixelHash(frameA.Img.Pix) == PixelHash(frameB.Img.Pix) {
		t.Fatal("material change did not alter pixel hash")
	}
	blueSeq := int32(-1)
	for _, d := range frameA.DrawOrder {
		if d.Material == "blue" {
			blueSeq = int32(d.Seq)
		}
	}
	if blueSeq < 0 {
		t.Fatal("blue instance not found in draw order")
	}
	diffOnBlue, diffTotal := 0, 0
	for idx := range frameA.Coverage {
		off := idx * 4
		if equalPixel(frameA.Img.Pix[off:off+4], frameB.Img.Pix[off:off+4]) {
			continue
		}
		diffTotal++
		if frameA.Coverage[idx] == blueSeq || frameB.Coverage[idx] == blueSeq {
			diffOnBlue++
		}
	}
	if diffTotal == 0 {
		t.Fatal("no differing pixels after material change")
	}
	if diffOnBlue != diffTotal {
		t.Fatalf("material change leaked outside the instance region: %d/%d pixels outside",
			diffTotal-diffOnBlue, diffTotal)
	}
}

// Save/load round-trip must preserve the pixel hash.
func TestRunRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	scene := DefaultScene()
	rec, err := renderRun(scene, dir)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadRun(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Record.PixelHash != rec.PixelHash {
		t.Fatalf("hash changed after round-trip: %s != %s",
			loaded.Record.PixelHash, rec.PixelHash)
	}
}

// Identical runs must compare as identical with no divergence.
func TestCompareIdentical(t *testing.T) {
	tmp := t.TempDir()
	scene := DefaultScene()
	if _, err := renderRun(scene, filepath.Join(tmp, "a")); err != nil {
		t.Fatal(err)
	}
	if _, err := renderRun(scene, filepath.Join(tmp, "b")); err != nil {
		t.Fatal(err)
	}
	a, err := LoadRun(filepath.Join(tmp, "a"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadRun(filepath.Join(tmp, "b"))
	if err != nil {
		t.Fatal(err)
	}
	diff, err := Compare(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if !diff.Identical || diff.First != nil {
		t.Fatalf("expected identical frames, got %d diff pixels", diff.DiffPixels)
	}
}
