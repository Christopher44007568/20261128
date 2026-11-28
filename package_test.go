package shotpack

import (
	"math"
	"testing"
)

func TestDemoPackageRoundTripAndMetadataRestore(t *testing.T) {
	pkg, err := DemoPackage(240, 135)
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Frames) != 2 {
		t.Fatalf("frame count: got %d, want 2", len(pkg.Frames))
	}
	low, high := pkg.Frames[0], pkg.Frames[1]
	if !(low.Metadata.Exposure.LinearScale < high.Metadata.Exposure.LinearScale) {
		t.Fatalf("expected low exposure before high exposure, got %.3f and %.3f",
			low.Metadata.Exposure.LinearScale, high.Metadata.Exposure.LinearScale)
	}
	if low.Metadata.Camera.ISO == high.Metadata.Camera.ISO &&
		low.Metadata.Camera.ApertureFNumber == high.Metadata.Camera.ApertureFNumber {
		t.Fatal("camera parameters should describe the exposure difference")
	}
	for _, frame := range pkg.Frames {
		if frame.Metadata.ColorSpace.Transfer != "srgb" {
			t.Fatalf("missing explicit transfer: %#v", frame.Metadata.ColorSpace)
		}
		if frame.Metadata.ColorSpace.Primaries != "BT.709" ||
			frame.Metadata.ColorSpace.WhitePoint != "D65" {
			t.Fatalf("incomplete color space: %#v", frame.Metadata.ColorSpace)
		}
	}

	dir := t.TempDir()
	if err := pkg.Write(dir); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPackage(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Frames) != 2 {
		t.Fatalf("loaded frame count: got %d, want 2", len(loaded.Frames))
	}

	lowLinear, err := loaded.Frames[0].SceneLinear()
	if err != nil {
		t.Fatal(err)
	}
	highLinear, err := loaded.Frames[1].SceneLinear()
	if err != nil {
		t.Fatal(err)
	}
	// This neutral patch stays below clipping in both exposures. Its recovered
	// scene values should agree even though the files are three stops apart.
	x, y := 240*277/1000, 135*515/1000
	offset := (y*240 + x) * 3
	for channel := 0; channel < 3; channel++ {
		a, b := lowLinear[offset+channel], highLinear[offset+channel]
		if math.Abs(a-b) > 0.002 {
			t.Fatalf("channel %d recovered differently: low=%g high=%g", channel, a, b)
		}
	}

	lowMean, err := loaded.Frames[0].MeanSceneLuminance()
	if err != nil {
		t.Fatal(err)
	}
	highMean, err := loaded.Frames[1].MeanSceneLuminance()
	if err != nil {
		t.Fatal(err)
	}
	relative := math.Abs(lowMean-highMean) / lowMean
	if relative > 0.10 {
		t.Fatalf("mean scene luminance differs by %.2f%%: low=%g high=%g",
			relative*100, lowMean, highMean)
	}
}

func TestReadbackUsesTransferMetadataNotFilename(t *testing.T) {
	pkg, err := DemoPackage(32, 18)
	if err != nil {
		t.Fatal(err)
	}
	frame := pkg.Frames[0]
	before, err := frame.MeanSceneLuminance()
	if err != nil {
		t.Fatal(err)
	}

	mutated := *frame
	mutated.Metadata.ColorSpace.Transfer = "linear"
	mutated.Metadata.File = "totally-unrelated-name.ppm"
	after, err := mutated.MeanSceneLuminance()
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(before-after) < before*0.05 {
		t.Fatalf("transfer metadata was not used: srgb=%g linear=%g", before, after)
	}
}

func TestRestoreNormalizesUsingSavedExposure(t *testing.T) {
	pkg, err := DemoPackage(48, 27)
	if err != nil {
		t.Fatal(err)
	}
	low := pkg.Frames[0]
	high := pkg.Frames[1]

	lowRestored, err := low.RestoreDisplay(DisplayOptions{ReferenceEV: 1})
	if err != nil {
		t.Fatal(err)
	}
	highRestored, err := high.RestoreDisplay(DisplayOptions{ReferenceEV: 1})
	if err != nil {
		t.Fatal(err)
	}
	if lowRestored.PPM.Width != low.Metadata.Width || highRestored.PPM.Width != high.Metadata.Width {
		t.Fatal("restored dimensions do not match source")
	}
	if lowRestored.ColorSpace.Transfer != "srgb" {
		t.Fatalf("unexpected output transfer: %q", lowRestored.ColorSpace.Transfer)
	}

	lowMean := meanPPMCodeValue(lowRestored.PPM)
	highMean := meanPPMCodeValue(highRestored.PPM)
	if math.Abs(lowMean-highMean)/lowMean > 0.10 {
		t.Fatalf("restored exposure images differ: low=%g high=%g", lowMean, highMean)
	}

	preserved, err := low.RestoreDisplay(DisplayOptions{PreserveCaptureExposure: true})
	if err != nil {
		t.Fatal(err)
	}
	if preserved.ExposureApplied {
		t.Fatal("preserve mode reported exposure compensation")
	}
	preservedMean := meanPPMCodeValue(preserved.PPM)
	if preservedMean >= lowMean {
		t.Fatalf("preserved capture should remain darker: preserved=%g normalized=%g",
			preservedMean, lowMean)
	}
}

func meanPPMCodeValue(p PPM) float64 {
	var sum float64
	for _, value := range p.Pixels {
		sum += float64(value)
	}
	return sum / float64(len(p.Pixels)) / float64(p.MaxValue)
}
