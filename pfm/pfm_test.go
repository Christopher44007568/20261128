package pfm

import (
	"bytes"
	"math"
	"testing"
)

func sampleImage(t *testing.T) *Image {
	t.Helper()
	im := NewRGB(12, 16)
	marker := DefaultMarker(im.Width, im.Height)
	for y := 0; y < im.Height; y++ {
		for x := 0; x < im.Width; x++ {
			base := (y*im.Width + x) * 3
			im.Pix[base] = float32(x) * 0.1
			im.Pix[base+1] = float32(y) * 0.2
			im.Pix[base+2] = 1.5 // highlight above 1 on every pixel
			if marker.TopContains(x, y, im.Width, im.Height) {
				im.Pix[base] = 4.0
			}
		}
	}
	nan := float32(math.NaN())
	im.Pix[0], im.Pix[1], im.Pix[2] = nan, nan, nan
	return im
}

func roundTrip(t *testing.T, im *Image, opts EncodeOptions) (*Image, Diagnostics) {
	t.Helper()
	var buf bytes.Buffer
	if err := Encode(&buf, im, opts); err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, diag, err := Decode(&buf, DecodeOptions{})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return got, diag
}

func TestConventionalRoundTrip(t *testing.T) {
	im := sampleImage(t)
	got, diag := roundTrip(t, im, EncodeOptions{LittleEndian: true})
	if diag.EndiannessFlipped {
		t.Fatalf("unexpected endianness flip: %+v", diag)
	}
	if !diag.FlippedVertically {
		t.Fatalf("bottom-up PFM must be flipped back to top-row-first")
	}
	assertSame(t, im, got)
}

func TestTopDownRoundTrip(t *testing.T) {
	im := sampleImage(t)
	got, diag := roundTrip(t, im, EncodeOptions{LittleEndian: true, TopDown: true})
	if diag.FlippedVertically {
		t.Fatalf("top-down payload must not be reversed, diag=%+v", diag)
	}
	assertSame(t, im, got)
}

func TestEndianMismatchRecovery(t *testing.T) {
	im := sampleImage(t)
	got, diag := roundTrip(t, im, EncodeOptions{
		LittleEndian:         true,
		HeaderEndianMismatch: true,
	})
	if !diag.EndiannessFlipped {
		t.Fatalf("expected endianness recovery, diag=%+v", diag)
	}
	assertSame(t, im, got)
}

func TestBothFaultsRecovery(t *testing.T) {
	im := sampleImage(t)
	got, diag := roundTrip(t, im, EncodeOptions{
		LittleEndian:         true,
		HeaderEndianMismatch: true,
		TopDown:              true,
	})
	if !diag.EndiannessFlipped || diag.FlippedVertically {
		t.Fatalf("unexpected diagnostics: %+v", diag)
	}
	assertSame(t, im, got)
}

func TestGrayscaleRoundTrip(t *testing.T) {
	im := NewGray(8, 6)
	marker := DefaultMarker(im.Width, im.Height)
	for i := range im.Pix {
		im.Pix[i] = 0.5
	}
	for y := 0; y < im.Height; y++ {
		for x := 0; x < im.Width; x++ {
			if marker.TopContains(x, y, im.Width, im.Height) {
				im.Pix[y*im.Width+x] = 9
			}
		}
	}
	// Middle row is invariant under vertical flip; also below the marker.
	im.Pix[im.Width*(im.Height/2)] = float32(math.NaN())
	got, _ := roundTrip(t, im, EncodeOptions{LittleEndian: true})
	if got.Channels != Grayscale {
		t.Fatalf("want grayscale, got %d", got.Channels)
	}
	assertSame(t, im, got)
}

func TestScaleApplied(t *testing.T) {
	im := NewGray(2, 2)
	for i := range im.Pix {
		im.Pix[i] = 2
	}
	var buf bytes.Buffer
	if err := Encode(&buf, im, EncodeOptions{LittleEndian: true, Scale: 0.5}); err != nil {
		t.Fatal(err)
	}
	got, _, err := Decode(&buf, DecodeOptions{TrustHeader: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range got.Pix {
		if v != 1 {
			t.Fatalf("scale not applied, got %v", v)
		}
	}
}

func assertSame(t *testing.T, want, got *Image) {
	t.Helper()
	if want.Width != got.Width || want.Height != got.Height || want.Channels != got.Channels {
		t.Fatalf("geometry mismatch: want %dx%dx%d got %dx%dx%d",
			want.Width, want.Height, want.Channels, got.Width, got.Height, got.Channels)
	}
	for i := range want.Pix {
		w, g := want.Pix[i], got.Pix[i]
		wn, gn := math.IsNaN(float64(w)), math.IsNaN(float64(g))
		if wn || gn {
			if wn != gn {
				t.Fatalf("NaN mismatch at %d: want %v got %v", i, w, g)
			}
			continue
		}
		if math.Float32bits(w) != math.Float32bits(g) {
			t.Fatalf("value mismatch at %d: want %v got %v", i, w, g)
		}
	}
}
