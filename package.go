package shotpack

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Frame struct {
	Metadata FrameMetadata
	Pixels   []uint16
}

func (f *Frame) PPM() PPM {
	width, height := f.Metadata.Width, f.Metadata.Height
	return PPM{
		Width:    width,
		Height:   height,
		MaxValue: f.Metadata.MaxValue,
		Pixels:   f.Pixels,
	}
}

type Package struct {
	Manifest Manifest
	Frames   []*Frame
}

func (p *Package) Validate() error {
	if p == nil {
		return errors.New("nil package")
	}
	if err := p.Manifest.Validate(); err != nil {
		return err
	}
	if len(p.Frames) != len(p.Manifest.Frames) {
		return fmt.Errorf("frame count: got %d, want %d", len(p.Frames), len(p.Manifest.Frames))
	}
	for i, frame := range p.Frames {
		if frame == nil {
			return fmt.Errorf("frames[%d] is nil", i)
		}
		if frame.Metadata != p.Manifest.Frames[i] {
			return fmt.Errorf("frames[%d] metadata does not match manifest", i)
		}
		if err := frame.PPM().Validate(); err != nil {
			return fmt.Errorf("frames[%d]: %w", i, err)
		}
	}
	return nil
}

func (p *Package) Frame(id string) (*Frame, error) {
	for _, frame := range p.Frames {
		if frame.Metadata.ID == id {
			return frame, nil
		}
	}
	return nil, fmt.Errorf("frame %q not found", id)
}

// Write stores binary P6 frames followed by the metadata manifest. Frame data
// is written before the manifest so a visible manifest always refers to images
// that were fully written.
func (p *Package) Write(dir string) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, frame := range p.Frames {
		data, err := MarshalPPM(frame.PPM())
		if err != nil {
			return fmt.Errorf("encode %s: %w", frame.Metadata.File, err)
		}
		if err := writeFileAtomic(filepath.Join(dir, frame.Metadata.File), data); err != nil {
			return err
		}
	}
	manifest, err := json.MarshalIndent(p.Manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	manifest = append(manifest, '\n')
	return writeFileAtomic(filepath.Join(dir, ManifestFilename), manifest)
}

func LoadPackage(dir string) (*Package, error) {
	raw, err := os.ReadFile(filepath.Join(dir, ManifestFilename))
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	if err := manifest.Validate(); err != nil {
		return nil, fmt.Errorf("validate manifest: %w", err)
	}

	pkg := &Package{Manifest: manifest, Frames: make([]*Frame, 0, len(manifest.Frames))}
	for _, meta := range manifest.Frames {
		frame, err := loadFrame(dir, meta)
		if err != nil {
			return nil, err
		}
		pkg.Frames = append(pkg.Frames, frame)
	}
	if err := pkg.Validate(); err != nil {
		return nil, err
	}
	return pkg, nil
}

func loadFrame(dir string, meta FrameMetadata) (*Frame, error) {
	path := filepath.Join(dir, meta.File)
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open frame %s: %w", meta.ID, err)
	}
	defer file.Close()

	img, err := ReadPPM(file)
	if err != nil {
		return nil, fmt.Errorf("read frame %s: %w", meta.ID, err)
	}
	if img.Width != meta.Width || img.Height != meta.Height {
		return nil, fmt.Errorf("frame %s dimensions: PPM %dx%d, metadata %dx%d",
			meta.ID, img.Width, img.Height, meta.Width, meta.Height)
	}
	if img.MaxValue != meta.MaxValue {
		return nil, fmt.Errorf("frame %s max value: PPM %d, metadata %d",
			meta.ID, img.MaxValue, meta.MaxValue)
	}
	return &Frame{Metadata: meta, Pixels: img.Pixels}, nil
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".shotpack-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return nil
}
