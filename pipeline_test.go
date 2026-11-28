package main

import (
	"os"
	"testing"
)

func TestLeakProducesSparsePixelErrors(t *testing.T) {
	frames, _, err := RunScenario()
	if err != nil {
		t.Fatal(err)
	}

	_, mismatchCount := countMismatches(frames.Normal, frames.Leak)
	if mismatchCount == 0 {
		t.Fatal("injected leak did not change any pixel")
	}
	totalPixels := frameWidth * frameHeight
	if mismatchCount >= totalPixels {
		t.Fatalf("leak affected every pixel (%d), expected sparse damage", mismatchCount)
	}

	x, y := firstMismatch(frames.Normal, frames.Leak)
	if x != 10 || y != 6 {
		t.Fatalf("first bad pixel = (%d,%d), want (10,6)", x, y)
	}
}

func TestFirstBadPixelBackReferencesScissorItems(t *testing.T) {
	frames, _, _ := RunScenario()
	diagnosis := Diagnose(frames)

	want := map[string]bool{
		"render_state.scissor.enabled": true,
		"render_state.scissor.rect":    true,
	}
	got := map[string]bool{}
	for _, path := range diagnosis.FirstBadPixel.StatePaths {
		got[path] = true
	}
	if !got["render_state.scissor.enabled"] || !got["render_state.scissor.rect"] {
		t.Fatalf("first bad pixel paths = %v, want scissor state items %v", got, want)
	}
	if got["render_state.blend.mode"] {
		t.Fatalf("first bad pixel incorrectly blamed blend: %v", got)
	}
}

func TestBlendWitnessBackReferencesBlendOnly(t *testing.T) {
	frames, _, _ := RunScenario()
	diagnosis := Diagnose(frames)
	if diagnosis.BlendWitness == nil {
		t.Fatal("expected a blend-only witness pixel")
	}
	if len(diagnosis.BlendWitness.StatePaths) != 1 ||
		diagnosis.BlendWitness.StatePaths[0] != "render_state.blend.mode" {
		t.Fatalf("blend witness paths = %v", diagnosis.BlendWitness.StatePaths)
	}
	if diagnosis.ScissorFixedCount == 0 || diagnosis.BlendFixedCount == 0 {
		t.Fatalf("counterfactual fix counts = scissor:%d blend:%d",
			diagnosis.ScissorFixedCount, diagnosis.BlendFixedCount)
	}
}

func TestTargetedRepairMatchesNormalWithoutFullFrameRedraw(t *testing.T) {
	frames, _, _ := RunScenario()
	diagnosis := Diagnose(frames)

	if !diagnosis.OutsideUntouched {
		t.Fatal("repair evidence shows pixels outside the damage rect changed")
	}
	if !diagnosis.FixedMatches {
		t.Fatal("targeted repair did not reconstruct the normal frame exactly")
	}
	damageArea := (diagnosis.Damage.X1 - diagnosis.Damage.X0 + 1) *
		(diagnosis.Damage.Y1 - diagnosis.Damage.Y0 + 1)
	if damageArea >= frameWidth*frameHeight {
		t.Fatal("damage rect covers the entire frame")
	}
	if diagnosis.RepairTouched > damageArea {
		t.Fatalf("repair wrote %d pixels, damage area allows only %d", diagnosis.RepairTouched, damageArea)
	}
	if diagnosis.RepairTouched == 0 {
		t.Fatal("repair recorded no pixel writes")
	}
}

func TestSnapshotsRecordBothPasses(t *testing.T) {
	_, snapshots, _ := RunScenario()
	if len(snapshots) != 5 {
		t.Fatalf("got %d snapshot sets, want 5", len(snapshots))
	}
	leakPassTwo := snapshots[1]
	var sawPassOne, sawPassTwo bool
	for _, snap := range leakPassTwo {
		if snap.PassID == 1 {
			sawPassOne = true
		}
		if snap.PassID == 2 && len(snap.EntryMismatches) > 0 {
			sawPassTwo = true
		}
	}
	if !sawPassOne || !sawPassTwo {
		t.Fatalf("missing per-pass audit records: pass1=%v pass2=%v", sawPassOne, sawPassTwo)
	}
}

func TestPPMOutputs(t *testing.T) {
	frames, _, _ := RunScenario()
	path := t.TempDir() + "/normal.ppm"
	if err := WritePPM(path, "test", frames.Normal); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 4 || string(data[0:2]) != "P6" {
		t.Fatalf("output is not a P6 PPM: %q", data[0:2])
	}
	expectedPayload := frameWidth * frameHeight * 3
	if len(data) <= expectedPayload {
		t.Fatal("PPM payload is smaller than the expected pixel data")
	}
}
