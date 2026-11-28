package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDemoProducesArtifactsAndPassingChecks(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rep report
	if err := json.Unmarshal(data, &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.Validation.ThinWallAndSlope.Passed {
		t.Fatal("thin-wall + slope validation failed")
	}
	if !rep.Validation.FloatingGap.Passed {
		t.Fatal("floating-gap validation failed")
	}
	if rep.Variants[0].Slope.RampSelfShadowPixels == 0 {
		t.Fatal("no-bias control did not expose ramp acne")
	}
	if rep.Variants[3].Slope.RampSelfShadowPixels != 0 {
		t.Fatal("receiver-plane variant still has ramp acne")
	}
	for _, name := range []string{
		"contact_bias_sweep.png",
		"scenario_checks.png",
		"contact_receiver_plane.png",
		"stripe_none.png",
		"floating_gap_overbias.png",
	} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing artifact %s: %v", name, err)
		}
	}
}
