package pack

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"assetpack/asset"
	"assetpack/preview"
	"assetpack/scan"
)

const textureSize = 32

// Build scans an input package and writes a self-contained package directory
// containing the packing list, payload textures and the error-colored preview.
// The manifest status is "fail" whenever the scan reports errors; building an
// error package still succeeds so the three comparison packages can be built
// side by side. Use Verify to gate acceptance of a built package.
func Build(dir string, in *asset.Input) (*asset.Manifest, error) {
	report := scan.Run(in)
	if err := os.MkdirAll(filepath.Join(dir, "textures"), 0o755); err != nil {
		return nil, err
	}

	// Work on a copy so texture source paths do not mutate the caller's input.
	assets := make([]*asset.Asset, len(in.Assets))
	for i, a := range in.Assets {
		cp := *a
		if a.Kind == asset.KindTexture {
			cp.Source = filepath.ToSlash(filepath.Join("textures", a.ID+".png"))
		}
		assets[i] = &cp
	}

	manifest := &asset.Manifest{
		PackageName: in.Name,
		Assets:      assets,
	}
	if report.HasErrors {
		manifest.Status = asset.StatusFail
	} else {
		manifest.Status = asset.StatusPass
	}
	for _, d := range report.Diagnostics {
		manifest.Diagnostics = append(manifest.Diagnostics, d.Message)
	}

	// Texture payloads.
	for _, a := range assets {
		if a.Kind != asset.KindTexture {
			continue
		}
		img := renderTexture(a)
		path := filepath.Join(dir, filepath.FromSlash(a.Source))
		if err := writePNG(path, img); err != nil {
			return nil, err
		}
	}

	// Error-colored preview and its layout map.
	previewImg, layout := preview.Render(report)
	if err := writePNG(filepath.Join(dir, "preview.png"), previewImg); err != nil {
		return nil, err
	}
	if err := writeJSON(filepath.Join(dir, "preview.json"), layout); err != nil {
		return nil, err
	}

	// Asset list is written before the manifest so it can be checksummed too.
	if err := writeJSON(filepath.Join(dir, "assets.json"), assets); err != nil {
		return nil, err
	}

	entries, err := hashFiles(dir, []string{
		"assets.json",
		"preview.png",
		"preview.json",
	})
	if err != nil {
		return nil, err
	}
	for _, a := range assets {
		if a.Kind == asset.KindTexture {
			textureEntry, hashErr := hashFile(dir, a.Source)
			if hashErr != nil {
				return nil, hashErr
			}
			entries = append(entries, textureEntry)
		}
	}
	manifest.Files = entries

	if err := writeJSON(filepath.Join(dir, "manifest.json"), manifest); err != nil {
		return nil, err
	}
	return manifest, nil
}

func renderTexture(a *asset.Asset) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, textureSize, textureSize))
	base := color.RGBA{R: a.Color[0], G: a.Color[1], B: a.Color[2], A: 255}
	light := lighterTexture(base)
	for y := 0; y < textureSize; y++ {
		for x := 0; x < textureSize; x++ {
			if (x/8+y/8)%2 == 0 {
				img.Set(x, y, light)
			} else {
				img.Set(x, y, base)
			}
		}
	}
	return img
}

func lighterTexture(c color.RGBA) color.RGBA {
	out := c
	for i := 0; i < 3; i++ {
		var v uint16
		switch i {
		case 0:
			v = uint16(c.R) + 55
		case 1:
			v = uint16(c.G) + 55
		case 2:
			v = uint16(c.B) + 55
		}
		if v > 255 {
			v = 255
		}
		switch i {
		case 0:
			out.R = uint8(v)
		case 1:
			out.G = uint8(v)
		case 2:
			out.B = uint8(v)
		}
	}
	return out
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func hashFiles(dir string, names []string) ([]asset.FileEntry, error) {
	var entries []asset.FileEntry
	for _, name := range names {
		entry, err := hashFile(dir, name)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func hashFile(dir, name string) (asset.FileEntry, error) {
	full := filepath.Join(dir, filepath.FromSlash(name))
	data, err := os.ReadFile(full)
	if err != nil {
		return asset.FileEntry{}, err
	}
	sum := sha256.Sum256(data)
	info, _ := os.Stat(full)
	var size int64
	if info != nil {
		size = info.Size()
	}
	return asset.FileEntry{
		Path:   filepath.ToSlash(name),
		Size:   size,
		SHA256: hex.EncodeToString(sum[:]),
	}, nil
}
