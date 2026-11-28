package shotpack

import (
	"fmt"
	"math"
)

type DisplayOptions struct {
	// ReferenceEV selects the common exposure used when comparing frames. Zero
	// means the scene-reference exposure (linear gain 1.0).
	ReferenceEV float64
	// PreserveCaptureExposure disables exposure normalization. The saved color
	// transfer is still used; only the exposure compensation is skipped.
	PreserveCaptureExposure bool
	// OutputColorSpace defaults to sRGB when its Name is empty.
	OutputColorSpace ColorSpace
}

type RestoredFrame struct {
	SourceFrameID   string
	SourceMetadata  FrameMetadata
	PPM             PPM
	ColorSpace      ColorSpace
	ReferenceEV     float64
	ExposureApplied bool
}

func DefaultDisplayOptions() DisplayOptions {
	return DisplayOptions{OutputColorSpace: SRGBColorSpace()}
}

// SceneLinear decodes a frame using only its stored transfer function and
// stored exposure gain. The resulting values are in scene-referred linear
// light, in the frame's declared primaries.
func (f *Frame) SceneLinear() ([]float64, error) {
	if f == nil {
		return nil, fmt.Errorf("frame is nil")
	}
	if err := f.PPM().Validate(); err != nil {
		return nil, err
	}
	if err := f.Metadata.ColorSpace.Validate(); err != nil {
		return nil, fmt.Errorf("frame color space: %w", err)
	}
	if !positiveFinite(f.Metadata.Exposure.LinearScale) {
		return nil, fmt.Errorf("frame exposure linear scale must be positive")
	}

	invScale := 1 / f.Metadata.Exposure.LinearScale
	linear := make([]float64, len(f.Pixels))
	for i, sample := range f.Pixels {
		coded := float64(sample) / float64(f.Metadata.MaxValue)
		value, err := DecodeTransfer(coded, f.Metadata.ColorSpace)
		if err != nil {
			return nil, err
		}
		linear[i] = value * invScale
	}
	return linear, nil
}

// MeanSceneLuminance returns relative luminance after metadata-driven
// linearization and exposure compensation. The luminance coefficients come
// from the frame's declared primaries.
func (f *Frame) MeanSceneLuminance() (float64, error) {
	linear, err := f.SceneLinear()
	if err != nil {
		return 0, err
	}
	if len(linear) == 0 {
		return 0, nil
	}
	matrix, err := colorSpaceToXYZ(f.Metadata.ColorSpace)
	if err != nil {
		return 0, err
	}
	var sum float64
	for i := 0; i < len(linear); i += 3 {
		sum += matrix[1][0]*linear[i] + matrix[1][1]*linear[i+1] + matrix[1][2]*linear[i+2]
	}
	return sum / float64(len(linear)/3), nil
}

func (f *Frame) RestoreDisplay(opts DisplayOptions) (*RestoredFrame, error) {
	if f == nil {
		return nil, fmt.Errorf("frame is nil")
	}
	if err := f.PPM().Validate(); err != nil {
		return nil, err
	}
	outputColor, err := resolveOutputColorSpace(opts.OutputColorSpace)
	if err != nil {
		return nil, err
	}
	if !finite(opts.ReferenceEV) {
		return nil, fmt.Errorf("reference EV must be finite")
	}
	if !positiveFinite(f.Metadata.Exposure.LinearScale) {
		return nil, fmt.Errorf("frame exposure linear scale must be positive")
	}
	transform, err := rgbTransform(f.Metadata.ColorSpace, outputColor)
	if err != nil {
		return nil, fmt.Errorf("color conversion: %w", err)
	}

	referenceScale := 1.0
	if !opts.PreserveCaptureExposure {
		referenceScale = math.Pow(2, opts.ReferenceEV) / f.Metadata.Exposure.LinearScale
	}

	pixels := make([]uint16, len(f.Pixels))
	for i := 0; i < len(f.Pixels); i += 3 {
		var source [3]float64
		for channel := 0; channel < 3; channel++ {
			coded := float64(f.Pixels[i+channel]) / float64(f.Metadata.MaxValue)
			linear, err := DecodeTransfer(coded, f.Metadata.ColorSpace)
			if err != nil {
				return nil, fmt.Errorf("decode transfer: %w", err)
			}
			source[channel] = linear * referenceScale
		}
		converted := multiplyVec3(transform, source)
		for channel := 0; channel < 3; channel++ {
			output, err := EncodeTransfer(converted[channel], outputColor)
			if err != nil {
				return nil, fmt.Errorf("encode transfer: %w", err)
			}
			pixels[i+channel] = uint16(math.Round(output * 65535))
		}
	}

	return &RestoredFrame{
		SourceFrameID:  f.Metadata.ID,
		SourceMetadata: f.Metadata,
		PPM: PPM{
			Width:    f.Metadata.Width,
			Height:   f.Metadata.Height,
			MaxValue: 65535,
			Pixels:   pixels,
		},
		ColorSpace:      outputColor,
		ReferenceEV:     opts.ReferenceEV,
		ExposureApplied: !opts.PreserveCaptureExposure,
	}, nil
}

func (p *Package) RestoreFrame(id string, opts DisplayOptions) (*RestoredFrame, error) {
	frame, err := p.Frame(id)
	if err != nil {
		return nil, err
	}
	return frame.RestoreDisplay(opts)
}

func (p *Package) RestoreAll(opts DisplayOptions) ([]*RestoredFrame, error) {
	restored := make([]*RestoredFrame, 0, len(p.Frames))
	for _, frame := range p.Frames {
		image, err := frame.RestoreDisplay(opts)
		if err != nil {
			return nil, fmt.Errorf("restore frame %s: %w", frame.Metadata.ID, err)
		}
		restored = append(restored, image)
	}
	return restored, nil
}

func resolveOutputColorSpace(cs ColorSpace) (ColorSpace, error) {
	if cs.Name == "" {
		cs = SRGBColorSpace()
	}
	if err := cs.Validate(); err != nil {
		return ColorSpace{}, fmt.Errorf("output color space: %w", err)
	}
	return cs, nil
}
