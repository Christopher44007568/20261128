package shotpack

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
)

const (
	FormatName       = "shotpack"
	FormatVersion    = 1
	ManifestFilename = "manifest.json"

	ReferenceISO            = 100.0
	ReferenceAperture       = 4.0
	ReferenceShutterSeconds = 1.0 / 60.0
)

// Manifest is the machine-readable half of a screenshot package. Every frame
// carries its own color and capture metadata so that no display decision has to
// be inferred from a filename.
type Manifest struct {
	Format    string          `json:"format"`
	Version   int             `json:"version"`
	Generator string          `json:"generator"`
	CreatedAt string          `json:"created_at"`
	Scene     SceneMetadata   `json:"scene"`
	Frames    []FrameMetadata `json:"frames"`
}

type SceneMetadata struct {
	ID           string `json:"id"`
	Description  string `json:"description"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	RadianceUnit string `json:"radiance_unit"`
}

type FrameMetadata struct {
	ID          string     `json:"id"`
	File        string     `json:"file"`
	PixelFormat string     `json:"pixel_format"`
	Width       int        `json:"width"`
	Height      int        `json:"height"`
	BitDepth    int        `json:"bit_depth"`
	MaxValue    int        `json:"max_value"`
	ByteOrder   string     `json:"byte_order"`
	ColorSpace  ColorSpace `json:"color_space"`
	Camera      Camera     `json:"camera"`
	Exposure    Exposure   `json:"exposure"`
}

type ColorSpace struct {
	Name       string  `json:"name"`
	Primaries  string  `json:"primaries"`
	WhitePoint string  `json:"white_point"`
	Transfer   string  `json:"transfer"`
	Gamma      float64 `json:"gamma,omitempty"`
}

// Camera records the capture settings. Exposure.LinearScale is authoritative
// when reading; these values make the package independently auditable.
type Camera struct {
	Make                  string  `json:"make"`
	Model                 string  `json:"model"`
	Lens                  string  `json:"lens"`
	FocalLengthMM         float64 `json:"focal_length_mm"`
	SensorWidthMM         float64 `json:"sensor_width_mm"`
	SensorHeightMM        float64 `json:"sensor_height_mm"`
	ISO                   float64 `json:"iso"`
	ApertureFNumber       float64 `json:"aperture_f_number"`
	ShutterSeconds        float64 `json:"shutter_seconds"`
	WhiteBalanceKelvin    float64 `json:"white_balance_kelvin"`
	ExposureCompensation  float64 `json:"exposure_compensation_ev"`
	ExposureReferenceNote string  `json:"exposure_reference_note,omitempty"`
}

type Exposure struct {
	EV          float64 `json:"ev"`
	EV100       float64 `json:"ev100"`
	RelativeEV  float64 `json:"relative_ev"`
	LinearScale float64 `json:"linear_scale"`
}

// ComputeExposure maps camera settings to a scene-reference linear gain. The
// reference capture is ISO 100, f/4, 1/60 s and has gain 1.0.
func ComputeExposure(c Camera) Exposure {
	scale := (c.ISO / ReferenceISO) *
		(c.ShutterSeconds / ReferenceShutterSeconds) *
		math.Pow(ReferenceAperture/c.ApertureFNumber, 2)
	scale *= math.Pow(2, c.ExposureCompensation)

	ev := math.Log2(c.ApertureFNumber * c.ApertureFNumber / c.ShutterSeconds)
	return Exposure{
		EV:          ev,
		EV100:       ev - math.Log2(c.ISO/ReferenceISO),
		RelativeEV:  math.Log2(scale),
		LinearScale: scale,
	}
}

func SRGBColorSpace() ColorSpace {
	return ColorSpace{
		Name:       "sRGB",
		Primaries:  "BT.709",
		WhitePoint: "D65",
		Transfer:   "srgb",
	}
}

func (m Manifest) Validate() error {
	if m.Format != FormatName {
		return fmt.Errorf("format: got %q, want %q", m.Format, FormatName)
	}
	if m.Version != FormatVersion {
		return fmt.Errorf("version: got %d, want %d", m.Version, FormatVersion)
	}
	if m.Scene.ID == "" {
		return errors.New("scene.id is required")
	}
	if m.Scene.Width <= 0 || m.Scene.Height <= 0 {
		return fmt.Errorf("scene dimensions must be positive, got %dx%d", m.Scene.Width, m.Scene.Height)
	}
	if m.Scene.RadianceUnit == "" {
		return errors.New("scene.radiance_unit is required")
	}
	if len(m.Frames) < 1 {
		return errors.New("manifest must contain at least one frame")
	}

	ids := make(map[string]bool, len(m.Frames))
	files := make(map[string]bool, len(m.Frames))
	for i, frame := range m.Frames {
		if err := frame.Validate(m.Scene); err != nil {
			return fmt.Errorf("frames[%d]: %w", i, err)
		}
		if ids[frame.ID] {
			return fmt.Errorf("frames[%d]: duplicate frame id %q", i, frame.ID)
		}
		if files[frame.File] {
			return fmt.Errorf("frames[%d]: duplicate frame file %q", i, frame.File)
		}
		ids[frame.ID] = true
		files[frame.File] = true
	}
	return nil
}

func (f FrameMetadata) Validate(scene SceneMetadata) error {
	if f.ID == "" {
		return errors.New("id is required")
	}
	if err := validateFrameFilename(f.File); err != nil {
		return err
	}
	if f.PixelFormat != "P6" {
		return fmt.Errorf("pixel_format: got %q, want P6", f.PixelFormat)
	}
	if f.Width != scene.Width || f.Height != scene.Height {
		return fmt.Errorf("dimensions %dx%d do not match scene %dx%d", f.Width, f.Height, scene.Width, scene.Height)
	}
	if f.BitDepth != 8 && f.BitDepth != 16 {
		return fmt.Errorf("bit_depth: got %d, want 8 or 16", f.BitDepth)
	}
	if f.MaxValue != (1<<f.BitDepth)-1 {
		return fmt.Errorf("max_value: got %d for %d-bit frame", f.MaxValue, f.BitDepth)
	}
	if f.ByteOrder != "big" {
		return fmt.Errorf("byte_order: got %q, want big", f.ByteOrder)
	}
	if err := f.ColorSpace.Validate(); err != nil {
		return fmt.Errorf("color_space: %w", err)
	}
	if err := f.Camera.Validate(); err != nil {
		return fmt.Errorf("camera: %w", err)
	}
	if err := f.Exposure.Validate(); err != nil {
		return fmt.Errorf("exposure: %w", err)
	}
	return nil
}

func (c ColorSpace) Validate() error {
	if c.Name == "" || c.Primaries == "" || c.WhitePoint == "" {
		return errors.New("name, primaries, and white_point are required")
	}
	if _, err := colorSpaceToXYZ(c); err != nil {
		return err
	}
	switch normalizeTransfer(c.Transfer) {
	case "srgb", "linear":
	case "gamma":
		if !positiveFinite(c.Gamma) {
			return errors.New("positive gamma is required for gamma transfer")
		}
	default:
		return fmt.Errorf("unsupported transfer %q (want srgb, linear, or gamma)", c.Transfer)
	}
	return nil
}

func (c Camera) Validate() error {
	if c.Make == "" || c.Model == "" {
		return errors.New("make and model are required")
	}
	positive := map[string]float64{
		"focal_length_mm":      c.FocalLengthMM,
		"sensor_width_mm":      c.SensorWidthMM,
		"sensor_height_mm":     c.SensorHeightMM,
		"iso":                  c.ISO,
		"aperture_f_number":    c.ApertureFNumber,
		"shutter_seconds":      c.ShutterSeconds,
		"white_balance_kelvin": c.WhiteBalanceKelvin,
	}
	for name, value := range positive {
		if !positiveFinite(value) {
			return fmt.Errorf("%s must be positive and finite", name)
		}
	}
	if !finite(c.ExposureCompensation) {
		return errors.New("exposure_compensation_ev must be finite")
	}
	return nil
}

func (e Exposure) Validate() error {
	if !finite(e.EV) || !finite(e.EV100) || !finite(e.RelativeEV) || !positiveFinite(e.LinearScale) {
		return errors.New("ev, ev100, relative_ev, and positive linear_scale are required")
	}
	return nil
}

func positiveFinite(v float64) bool {
	return v > 0 && finite(v)
}

func finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validateFrameFilename(name string) error {
	if name == "" {
		return errors.New("file is required")
	}
	if filepath.IsAbs(name) || filepath.Base(name) != name {
		return fmt.Errorf("file %q must be a base filename", name)
	}
	if strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return fmt.Errorf("file %q must not contain path separators", name)
	}
	if !strings.EqualFold(filepath.Ext(name), ".ppm") {
		return fmt.Errorf("file %q must have a .ppm extension", name)
	}
	return nil
}
