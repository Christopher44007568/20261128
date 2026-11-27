package cli

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"pfmtool/hdrcompare"
	"pfmtool/orient"
	"pfmtool/pfm"
	"pfmtool/scene"
	"pfmtool/tonemap"
)

// Case describes one malformed input and how each decoder behaves on it.
type Case struct {
	Name        string
	File        string
	Diagnostics pfm.Diagnostics
	NaiveReport hdrcompare.Report
	AutoReport  hdrcompare.Report
}

// RunDemo builds the synthetic scene, emits reference and malformed PFM
// files, recovers them with auto detection, writes them back, and renders
// original / re-read / overlay previews plus a verification report.
func RunDemo(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	original := scene.Build()
	marker := pfm.DefaultMarker(original.Width, original.Height)

	refPath := filepath.Join(outDir, "scene.pfm")
	if err := writePFM(refPath, original, pfm.EncodeOptions{LittleEndian: true}); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, "00_original.png"), tonemap.Render(original, tonemap.DefaultOptions())); err != nil {
		return err
	}

	variants := []struct {
		name string
		opts pfm.EncodeOptions
	}{
		{name: "swap_endian", opts: pfm.EncodeOptions{LittleEndian: true, HeaderEndianMismatch: true}},
		{name: "rows_topdown", opts: pfm.EncodeOptions{LittleEndian: true, TopDown: true}},
		{name: "both_broken", opts: pfm.EncodeOptions{
			LittleEndian: true, HeaderEndianMismatch: true, TopDown: true,
		}},
	}

	cases := make([]Case, 0, len(variants))
	displayOpts := tonemap.DefaultOptions()
	for idx, v := range variants {
		path := filepath.Join(outDir, fmt.Sprintf("%02d_%s.pfm", idx+1, v.name))
		if err := writePFM(path, original, v.opts); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		naive, _, err := pfm.Decode(bytes.NewReader(data), pfm.DecodeOptions{TrustHeader: true})
		if err != nil {
			return fmt.Errorf("%s naive decode: %w", v.name, err)
		}
		recovered, diag, err := pfm.Decode(bytes.NewReader(data), pfm.DecodeOptions{})
		if err != nil {
			return fmt.Errorf("%s auto decode: %w", v.name, err)
		}

		roundTripPath := filepath.Join(outDir, fmt.Sprintf("%02d_%s_fixed.pfm", idx+1, v.name))
		if err := writePFM(roundTripPath, recovered, pfm.EncodeOptions{LittleEndian: true}); err != nil {
			return err
		}
		reread, err := readPFM(roundTripPath)
		if err != nil {
			return err
		}

		base := fmt.Sprintf("%02d_%s", idx+1, v.name)
		if err := writePNG(filepath.Join(outDir, base+"_naive.png"), tonemap.Render(naive, displayOpts)); err != nil {
			return err
		}
		if err := writeRenders(outDir, base, recovered, reread, marker, diag); err != nil {
			return err
		}

		cases = append(cases, Case{
			Name:        v.name,
			File:        path,
			Diagnostics: diag,
			NaiveReport: hdrcompare.Compare(original, naive, 3),
			AutoReport:  hdrcompare.Compare(original, recovered, 3),
		})
	}

	finalReport := hdrcompare.Compare(original, mustRead(filepath.Join(outDir, "03_both_broken_fixed.pfm")), 5)
	return os.WriteFile(filepath.Join(outDir, "report.txt"),
		[]byte(renderReport(cases, finalReport)), 0o644)
}

func writeRenders(outDir, base string, recovered, reread *pfm.Image, marker pfm.MarkerGeometry, diag pfm.Diagnostics) error {
	opts := tonemap.DefaultOptions()
	preview := tonemap.Render(recovered, opts)
	if err := writePNG(filepath.Join(outDir, base+"_recovered.png"), preview); err != nil {
		return err
	}
	overlayPreview := orient.Annotate(tonemap.Render(reread, opts), marker, orient.FromDiagnostics(diag))
	if err := writePNG(filepath.Join(outDir, base+"_overlay.png"), overlayPreview); err != nil {
		return err
	}
	return writePNG(filepath.Join(outDir, base+"_reread.png"), tonemap.Render(reread, opts))
}

func writePFM(path string, im *pfm.Image, opts pfm.EncodeOptions) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return pfm.Encode(f, im, opts)
}

func readPFM(path string) (*pfm.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	im, _, err := pfm.Decode(f, pfm.DecodeOptions{})
	return im, err
}

func mustRead(path string) *pfm.Image {
	im, err := readPFM(path)
	if err != nil {
		panic(err)
	}
	return im
}

func writePNG(path string, im image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, im)
}
