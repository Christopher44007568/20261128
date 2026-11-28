package shotpack

import (
	"fmt"
	"math"
	"time"
)

const demoGenerator = "shotpack/1 (Go standard library)"

func Capture(scene *Scene, id, file string, camera Camera, colorSpace ColorSpace) (*Frame, error) {
	if scene == nil {
		return nil, fmt.Errorf("scene is nil")
	}
	sceneMeta := scene.Metadata()
	if err := camera.Validate(); err != nil {
		return nil, fmt.Errorf("camera: %w", err)
	}
	if err := colorSpace.Validate(); err != nil {
		return nil, fmt.Errorf("color space: %w", err)
	}
	exposure := ComputeExposure(camera)
	if err := exposure.Validate(); err != nil {
		return nil, fmt.Errorf("exposure: %w", err)
	}

	meta := FrameMetadata{
		ID:          id,
		File:        file,
		PixelFormat: "P6",
		Width:       scene.Width,
		Height:      scene.Height,
		BitDepth:    16,
		MaxValue:    65535,
		ByteOrder:   "big",
		ColorSpace:  colorSpace,
		Camera:      camera,
		Exposure:    exposure,
	}
	if err := meta.Validate(sceneMeta); err != nil {
		return nil, err
	}

	pixels := make([]uint16, scene.Width*scene.Height*3)
	for y := 0; y < scene.Height; y++ {
		for x := 0; x < scene.Width; x++ {
			radiance := scene.RadianceAt(x, y)
			offset := (y*scene.Width + x) * 3
			for channel := 0; channel < 3; channel++ {
				exposed := radiance[channel] * exposure.LinearScale
				coded, err := EncodeTransfer(exposed, colorSpace)
				if err != nil {
					return nil, err
				}
				pixels[offset+channel] = uint16(math.Round(coded * float64(meta.MaxValue)))
			}
		}
	}
	return &Frame{Metadata: meta, Pixels: pixels}, nil
}

// DemoCameras returns the two simulated captures of the same scene. The second
// camera is roughly three stops brighter, not a different scene.
func DemoCameras() [2]Camera {
	return [2]Camera{
		{
			Make:                 "Shotpack Labs",
			Model:                "SimCam 1",
			Lens:                 "35mm fixed",
			FocalLengthMM:        35,
			SensorWidthMM:        36,
			SensorHeightMM:       20.25,
			ISO:                  100,
			ApertureFNumber:      5.6,
			ShutterSeconds:       1.0 / 125.0,
			WhiteBalanceKelvin:   6500,
			ExposureCompensation: 0,
		},
		{
			Make:                 "Shotpack Labs",
			Model:                "SimCam 1",
			Lens:                 "35mm fixed",
			FocalLengthMM:        35,
			SensorWidthMM:        36,
			SensorHeightMM:       20.25,
			ISO:                  400,
			ApertureFNumber:      4,
			ShutterSeconds:       1.0 / 125.0,
			WhiteBalanceKelvin:   6500,
			ExposureCompensation: 0,
		},
	}
}

func DemoPackage(width, height int) (*Package, error) {
	scene, err := NewDemoScene(width, height)
	if err != nil {
		return nil, err
	}
	colorSpace := SRGBColorSpace()
	cameras := DemoCameras()
	frames := make([]*Frame, 0, len(cameras))
	for i, specs := range []struct {
		id, file string
	}{
		{id: "low-exposure", file: "scene-low.ppm"},
		{id: "high-exposure", file: "scene-high.ppm"},
	} {
		frame, err := Capture(scene, specs.id, specs.file, cameras[i], colorSpace)
		if err != nil {
			return nil, err
		}
		frames = append(frames, frame)
	}

	manifest := Manifest{
		Format:    FormatName,
		Version:   FormatVersion,
		Generator: demoGenerator,
		CreatedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Scene:     scene.Metadata(),
		Frames:    []FrameMetadata{frames[0].Metadata, frames[1].Metadata},
	}
	pkg := &Package{Manifest: manifest, Frames: frames}
	if err := pkg.Validate(); err != nil {
		return nil, err
	}
	return pkg, nil
}
