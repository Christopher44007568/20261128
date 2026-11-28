package pack_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"assetpack/asset"
	"assetpack/fixtures"
	"assetpack/pack"
)

func TestBuildAndVerifyThreeComparisonPackages(t *testing.T) {
	root := t.TempDir()

	cases := []struct {
		name       string
		in         *asset.Input
		wantStatus string
		wantCode   string
	}{
		{fixtures.NameComplete, fixtures.Complete(), asset.StatusPass, ""},
		{fixtures.NameMissingTexture, fixtures.MissingTexture(), asset.StatusFail, scanMissingTex},
		{fixtures.NameCycle, fixtures.Cycle(), asset.StatusFail, scanCycle},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(root, tc.name)
			manifest, err := pack.Build(dir, tc.in)
			if err != nil {
				t.Fatalf("build: %v", err)
			}
			if manifest.Status != tc.wantStatus {
				t.Fatalf("status = %s, want %s", manifest.Status, tc.wantStatus)
			}
			if tc.wantCode != "" && !containsCode(manifest.Diagnostics, tc.wantCode) {
				t.Fatalf("manifest diagnostics %v do not mention %s",
					manifest.Diagnostics, tc.wantCode)
			}

			res, err := pack.Verify(dir)
			switch tc.wantStatus {
			case asset.StatusPass:
				if err != nil {
					t.Fatalf("healthy package failed verification: %v", err)
				}
			case asset.StatusFail:
				if err == nil {
					t.Fatal("broken package was accepted as a pass")
				}
				if res == nil || res.Status != asset.StatusFail {
					t.Fatalf("broken package result = %+v, want fail", res)
				}
			}
		})
	}
}

func TestDuplicateIDPackageFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), fixtures.NameDuplicateID)
	manifest, err := pack.Build(dir, fixtures.DuplicateID())
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if manifest.Status != asset.StatusFail {
		t.Fatalf("status = %s, want fail", manifest.Status)
	}
	if _, err := pack.Verify(dir); err == nil {
		t.Fatal("duplicate-id package was accepted as a pass")
	}
}

func TestAllBlackPreviewIsRejected(t *testing.T) {
	dir := filepath.Join(t.TempDir(), fixtures.NameMissingTexture)
	if _, err := pack.Build(dir, fixtures.MissingTexture()); err != nil {
		t.Fatalf("build: %v", err)
	}

	black := image.NewRGBA(image.Rect(0, 0, 16, 16))
	f, err := os.Create(filepath.Join(dir, "preview.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, black); err != nil {
		t.Fatal(err)
	}
	f.Close()

	_, err = pack.Verify(dir)
	if err == nil || !strings.Contains(err.Error(), "black") {
		t.Fatalf("expected all-black rejection, got %v", err)
	}
}

func TestTamperedChecksumIsRejected(t *testing.T) {
	dir := filepath.Join(t.TempDir(), fixtures.NameComplete)
	if _, err := pack.Build(dir, fixtures.Complete()); err != nil {
		t.Fatalf("build: %v", err)
	}

	manifestPath := filepath.Join(dir, "manifest.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	// Corrupt a recorded digest: the payload on disk stays untouched, so the
	// gate must catch the mismatch during re-hashing.
	tampered := strings.Replace(string(data),
		`"sha256": "`, `"sha256": "0000`, 1)
	if err := os.WriteFile(manifestPath, []byte(tampered), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err = pack.Verify(dir)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
}

func TestPreviewColorMismatchIsRejected(t *testing.T) {
	dir := filepath.Join(t.TempDir(), fixtures.NameMissingTexture)
	if _, err := pack.Build(dir, fixtures.MissingTexture()); err != nil {
		t.Fatalf("build: %v", err)
	}

	// Repaint the preview with a solid unrelated color while keeping the
	// layout map unchanged: the gate must notice the mismatch.
	f, err := os.Create(filepath.Join(dir, "preview.png"))
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 352, 368))
	for y := 0; y < 368; y++ {
		for x := 0; x < 352; x++ {
			img.Set(x, y, color.RGBA{R: 1, G: 2, B: 3, A: 255})
		}
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	_, err = pack.Verify(dir)
	if err == nil || !strings.Contains(err.Error(), "preview colors") {
		t.Fatalf("expected preview-color rejection, got %v", err)
	}
}

const (
	scanMissingTex = "missing texture"
	scanCycle      = "cycle"
)

func containsCode(diagnostics []string, code string) bool {
	for _, d := range diagnostics {
		if strings.Contains(d, code) {
			return true
		}
	}
	return false
}
