package main

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plyviz/artifact"
)

const fieldOrderSample = `ply
format ascii 1.0
comment adversarial property order: color, normal, confidence interleaved
element vertex 9
property float confidence
property uchar blue
property float nx
property float x
property uchar green
property float y
property float ny
property float z
property uchar red
property float nz
property list uchar int unknown_vertex_list
element face 2
property list uchar int vertex_indices
end_header
0.2 0 0 0 0 0 0 0 255 1 1 42
0.4 0 0 1 255 0 0 0 0 1 1 43
0.6 255 0 2 0 0 0 0 0 1 1 44
0.8 0 0 0 0 1 0 0 255 1 1 45
1.0 0 0 1 255 1 0 0 0 1 1 46
0.5 255 0 2 0 1 0 0 0 1 1 47
0.3 0 0 0 0 2 0 0 255 1 1 48
0.7 0 0 1 255 2 0 0 0 1 1 49
0.9 255 0 2 0 2 0 0 0 1 1 50
3 0 1 2
3 3 4 5
`

func TestCLIProducesMappedColorAndNormalError(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.ply")
	if err := os.WriteFile(input, []byte(fieldOrderSample), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "result")
	var stdout, stderr bytes.Buffer
	code := run([]string{
		input, "--out", outDir, "--width", "128", "--height", "128", "--point-radius", "0",
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit=%d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	for _, name := range []string{
		artifact.MappingJSONName, artifact.MappingCSVName,
		artifact.ColorMapName, artifact.NormalErrorName,
	} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}

	mappingData, err := os.ReadFile(filepath.Join(outDir, artifact.MappingJSONName))
	if err != nil {
		t.Fatal(err)
	}
	var mapping struct {
		Roles map[string]struct {
			Property string `json:"property"`
			Index    int    `json:"index"`
		} `json:"roles"`
	}
	if err := json.Unmarshal(mappingData, &mapping); err != nil {
		t.Fatalf("mapping JSON: %v", err)
	}
	for role, property := range map[string]string{
		"color.r": "red", "color.g": "green", "color.b": "blue",
		"normal.x": "nx", "normal.y": "ny", "normal.z": "nz",
		"confidence": "confidence",
	} {
		if got := mapping.Roles[role].Property; got != property {
			t.Errorf("role %s maps to %q, want %q", role, got, property)
		}
	}

	pngFile, err := os.Open(filepath.Join(outDir, artifact.ColorMapName))
	if err != nil {
		t.Fatal(err)
	}
	defer pngFile.Close()
	img, err := png.Decode(pngFile)
	if err != nil {
		t.Fatalf("decode color PNG: %v", err)
	}
	if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
		t.Errorf("color image size = %v, want 128x128", img.Bounds())
	}
	foundRed, foundBlue := false, false
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r > 0xf000 && g < 0x1000 && b < 0x1000 {
				foundRed = true
			}
			if b > 0xf000 && r < 0x1000 && g < 0x1000 {
				foundBlue = true
			}
		}
	}
	if !foundRed || !foundBlue {
		t.Errorf("rendered colors: foundRed=%v foundBlue=%v", foundRed, foundBlue)
	}
	if !strings.Contains(stdout.String(), "normal error: valid=9") {
		t.Errorf("summary lacks valid normal error count:\n%s", stdout.String())
	}
}

func TestCLITruncatedFileWritesNothing(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "truncated.ply")
	truncated := strings.TrimSpace(fieldOrderSample)
	truncated = truncated[:strings.LastIndex(truncated, " ")]
	if err := os.WriteFile(input, []byte(truncated), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "result")
	var stdout, stderr bytes.Buffer
	code := run([]string{input, "-o", outDir}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("truncated input unexpectedly succeeded\nstdout:\n%s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "truncated") {
		t.Errorf("error does not explain truncation:\n%s", stderr.String())
	}
	if _, err := os.Stat(outDir); !os.IsNotExist(err) {
		t.Errorf("output directory exists after failure: %v", err)
	}
}

func TestCLIParseAllowsOptionsAfterInput(t *testing.T) {
	cfg, help, err := parseCLI([]string{"cloud.ply", "--width=320", "--projection", "auto", "-o", "tmp"})
	if err != nil || help {
		t.Fatalf("parseCLI: help=%v err=%v", help, err)
	}
	if cfg.input != "cloud.ply" || cfg.render.Width != 320 ||
		cfg.render.Projection != "auto" || cfg.outputDir != "tmp" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}
