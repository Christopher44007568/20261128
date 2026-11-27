package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDemoArtifacts(t *testing.T) {
	dir := t.TempDir()
	if err := RunDemo(dir); err != nil {
		t.Fatalf("RunDemo: %v", err)
	}
	expected := []string{
		"scene.pfm",
		"00_original.png",
		"01_swap_endian.pfm",
		"01_swap_endian_naive.png",
		"01_swap_endian_recovered.png",
		"01_swap_endian_reread.png",
		"01_swap_endian_overlay.png",
		"02_rows_topdown.pfm",
		"03_both_broken.pfm",
		"03_both_broken_fixed.pfm",
		"report.txt",
	}
	for _, name := range expected {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("artifact %s: %v", name, err)
		}
	}
	report, err := os.ReadFile(filepath.Join(dir, "report.txt"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(report)
	for _, want := range []string{
		"nanPreserved=true",
		"highlightsKept=true",
		"auto recovered        mismatchChannels=0",
		"no clamp is applied",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("report missing %q", want)
		}
	}
}
