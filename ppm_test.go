package shotpack

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestPPM16BitRoundTrip(t *testing.T) {
	want := PPM{
		Width:    2,
		Height:   1,
		MaxValue: 65535,
		Pixels:   []uint16{0, 1, 32768, 65534, 65535, 12345},
	}
	data, err := MarshalPPM(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("P6\n2 1\n65535\n")) {
		t.Fatalf("unexpected PPM header: %q", data[:15])
	}
	got, err := ParsePPM(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("round trip mismatch:\n got %#v\nwant %#v", *got, want)
	}
}

func TestPPM8BitWithComments(t *testing.T) {
	header := "P6\n# generated screenshot\n2 1\n255\n"
	data := append([]byte(header), 0, 1, 2, 253, 254, 255)
	got, err := ParsePPM(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []uint16{0, 1, 2, 253, 254, 255}
	if got.Width != 2 || got.Height != 1 || got.MaxValue != 255 {
		t.Fatalf("unexpected metadata: %#v", got)
	}
	if !reflect.DeepEqual(got.Pixels, want) {
		t.Fatalf("pixels: got %v, want %v", got.Pixels, want)
	}
}

func TestPPMRejectsTruncatedAndTrailingData(t *testing.T) {
	valid, err := MarshalPPM(PPM{Width: 1, Height: 1, MaxValue: 65535, Pixels: []uint16{1, 2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParsePPM(valid[:len(valid)-1]); err == nil {
		t.Fatal("truncated raster was accepted")
	}
	if _, err := ParsePPM(append(valid, 0)); err == nil {
		t.Fatal("trailing raster data was accepted")
	}
	if _, err := ParsePPM([]byte("p3\n1 1\n255\n\x00\x00\x00")); err == nil {
		t.Fatal("non-P6 PPM was accepted")
	}
}

func TestManifestRejectsUnsafeFramePath(t *testing.T) {
	pkg, err := DemoPackage(16, 9)
	if err != nil {
		t.Fatal(err)
	}
	pkg.Manifest.Frames[0].File = "../scene.ppm"
	err = pkg.Manifest.Validate()
	if err == nil || !strings.Contains(err.Error(), "base filename") {
		t.Fatalf("unsafe path error: %v", err)
	}
}
