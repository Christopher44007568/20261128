package pack

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"assetpack/asset"
	"assetpack/preview"
	"assetpack/scan"
)

// Result is the outcome of verifying a built package.
type Result struct {
	PackageName string
	Status      string
	Diagnostics []string
}

// Verify reloads a package from disk and enforces the acceptance gate:
//   - the stored manifest status must match a fresh dependency scan,
//   - every preview cell color must match its scan badge,
//   - the preview must not be an all-black image,
//   - all manifest file checksums must still match the payload.
//
// A package whose scan found errors returns an error so a broken package can
// never be accepted as a pass.
func Verify(dir string) (*Result, error) {
	manifest, err := loadManifest(dir)
	if err != nil {
		return nil, fmt.Errorf("load manifest: %w", err)
	}

	in := &asset.Input{Name: manifest.PackageName, Assets: manifest.Assets}
	report := scan.Run(in)

	res := &Result{
		PackageName: manifest.PackageName,
		Status:      manifest.Status,
		Diagnostics: manifest.Diagnostics,
	}

	var problems []string

	wantStatus := asset.StatusPass
	if report.HasErrors {
		wantStatus = asset.StatusFail
	}
	if manifest.Status != wantStatus {
		problems = append(problems, fmt.Sprintf(
			"manifest status %q does not match scan result %q", manifest.Status, wantStatus))
	}

	if err := verifyChecksums(dir, manifest); err != nil {
		problems = append(problems, err.Error())
	}

	if err := verifyPreviewColors(dir, report); err != nil {
		problems = append(problems, err.Error())
	}

	if report.HasErrors {
		problems = append(problems, fmt.Sprintf(
			"package %q rejected: %d preview-stage error(s): %s",
			manifest.PackageName, len(report.Diagnostics),
			joinMessages(report.Diagnostics)))
	}
	if len(problems) > 0 {
		return res, fmt.Errorf("verification failed: %s", joinPlain(problems))
	}
	return res, nil
}

func loadManifest(dir string) (*asset.Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var manifest asset.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	return &manifest, nil
}

func verifyChecksums(dir string, manifest *asset.Manifest) error {
	var problems []string
	for _, entry := range manifest.Files {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(entry.Path)))
		if err != nil {
			problems = append(problems, fmt.Sprintf("missing payload %q", entry.Path))
			continue
		}
		sum := sha256Sum(data)
		if sum != entry.SHA256 {
			problems = append(problems, fmt.Sprintf(
				"checksum mismatch for %q", entry.Path))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("integrity: %s", joinPlain(problems))
	}
	return nil
}

func verifyPreviewColors(dir string, report *scan.Report) error {
	f, err := os.Open(filepath.Join(dir, "preview.png"))
	if err != nil {
		return fmt.Errorf("preview: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return fmt.Errorf("preview decode: %w", err)
	}

	layoutData, err := os.ReadFile(filepath.Join(dir, "preview.json"))
	if err != nil {
		return fmt.Errorf("preview layout: %w", err)
	}
	var layout preview.Layout
	if err := json.Unmarshal(layoutData, &layout); err != nil {
		return fmt.Errorf("preview layout decode: %w", err)
	}

	allBlack := true
	var problems []string
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r|g|b != 0 {
				allBlack = false
			}
		}
	}
	if allBlack {
		return fmt.Errorf("preview is entirely black; error sources are not visible")
	}

	for _, cell := range layout.Cells {
		want := preview.ColorForBadge(cell.Node.Badge)
		cx, cy := cell.X+cell.Size/2, cell.Y+cell.Size/2
		gotR, gotG, gotB, _ := img.At(cx, cy).RGBA()
		got := [3]uint32{gotR >> 8, gotG >> 8, gotB >> 8}
		exp := [3]uint32{uint32(want.R), uint32(want.G), uint32(want.B)}
		// Center pixels may sit on a pattern stripe, so accept either the base
		// color or its lighter variant; reject any unrelated color.
		light := lighterRGBA(want)
		expLight := [3]uint32{uint32(light.R), uint32(light.G), uint32(light.B)}
		if got != exp && got != expLight {
			problems = append(problems, fmt.Sprintf(
				"cell %d (%s/%s) color does not match badge %s",
				cell.Index, cell.Node.ID, cell.Node.Kind, cell.Node.Badge))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("preview colors: %s", joinPlain(problems))
	}
	return nil
}

func lighterRGBA(c color.RGBA) color.RGBA {
	scale := func(v uint8) uint8 {
		s := uint16(v) + 70
		if s > 255 {
			s = 255
		}
		return uint8(s)
	}
	return color.RGBA{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: 255}
}

func sha256Sum(data []byte) string {
	h := sha256.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func joinMessages(diags []scan.Diagnostic) string {
	msgs := make([]string, len(diags))
	for i, d := range diags {
		msgs[i] = d.Message
	}
	return joinPlain(msgs)
}

func joinPlain(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += "; "
		}
		out += p
	}
	return out
}
