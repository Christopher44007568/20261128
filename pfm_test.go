package main

import (
	"encoding/binary"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// TestRoundTripBitExact writes an image containing finite values
// (including negatives and denormals), NaN payloads and Inf, reads it
// back, and requires every finite pixel to be bit-identical.
func TestRoundTripBitExact(t *testing.T) {
	img := NewFloatImage(37, 23, true)
	rng := rand.New(rand.NewSource(7))
	for i := range img.Pix {
		img.Pix[i] = math.Float32bits(float32(rng.NormFloat64() * 1000))
	}
	img.Pix[0] = 0x00000001
	img.Pix[1] = 0x7f7fffff
	img.Pix[2] = 0xff7fffff
	img.Pix[3] = 0x7fc00000
	img.Pix[4] = 0x7fa5a5a5
	img.Pix[5] = 0x7f800000
	img.Pix[6] = 0xff800000

	path := filepath.Join(t.TempDir(), "rt.pfm")
	if err := WritePFM(path, img); err != nil {
		t.Fatal(err)
	}
	back, err := ReadPFM(path)
	if err != nil {
		t.Fatal(err)
	}
	if back.Width != img.Width || back.Height != img.Height || back.Color != img.Color {
		t.Fatalf("geometry mismatch: %+v", back)
	}
	checked := 0
	for i, bits := range img.Pix {
		f := float64(math.Float32frombits(bits))
		if math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		checked++
		if back.Pix[i] != bits {
			t.Fatalf("finite pixel %d: wrote %#08x read %#08x", i, bits, back.Pix[i])
		}
	}
	if checked == 0 {
		t.Fatal("no finite pixels checked")
	}
	for _, i := range []int{3, 4, 5, 6} {
		if back.Pix[i] != img.Pix[i] {
			t.Fatalf("special pixel %d: wrote %#08x read %#08x", i, img.Pix[i], back.Pix[i])
		}
	}
}

func TestClassifyBits(t *testing.T) {
	const maxB = 1e4
	cases := []struct {
		bits uint32
		want PixClass
	}{
		{math.Float32bits(1.0), Good},
		{math.Float32bits(0), Good},
		{0x7fc00000, ClassNaN},
		{0x7f800000, ClassInf},
		{0xff800000, ClassInf},
		{math.Float32bits(-0.001), ClassNegative},
		{math.Float32bits(1e30), ClassSuperBright},
		{math.Float32bits(maxB), Good},
	}
	for _, c := range cases {
		if got := classifyBits(c.bits, maxB); got != c.want {
			t.Errorf("classifyBits(%#08x) = %v, want %v", c.bits, got, c.want)
		}
	}
}

// TestRepair checks that repair removes all bad samples, never touches
// good ones, and that a repaired image round-trips bit-exactly.
func TestRepair(t *testing.T) {
	img := GenScene(64, 48, 1)
	const maxB = 1e4
	mask := DetectBad(img, maxB)
	if len(CountClasses(mask)) == 0 {
		t.Fatal("generator produced no defects")
	}
	ch := img.Channels()
	goodBefore := map[int]uint32{}
	for p, m := range mask {
		if m == Good {
			for c := 0; c < ch; c++ {
				goodBefore[p*ch+c] = img.Pix[p*ch+c]
			}
		}
	}
	Repair(img, mask, maxB)
	for i, bits := range goodBefore {
		if img.Pix[i] != bits {
			t.Fatalf("good sample %d modified by repair", i)
		}
	}
	for i, bits := range img.Pix {
		if k := classifyBits(bits, maxB); k != Good {
			t.Fatalf("pixel %d still bad after repair: %v", i, k)
		}
	}
	path := filepath.Join(t.TempDir(), "fixed.pfm")
	if err := WritePFM(path, img); err != nil {
		t.Fatal(err)
	}
	back, err := ReadPFM(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, bits := range img.Pix {
		if back.Pix[i] != bits {
			t.Fatalf("repaired pixel %d not bit-identical after round trip", i)
		}
	}
}

// TestReadBigEndianGray writes a big-endian grayscale PFM by hand
// (positive scale) and checks geometry, row flip and values.
func TestReadBigEndianGray(t *testing.T) {
	path := filepath.Join(t.TempDir(), "be.pfm")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("Pf\n3 2\n1.0\n"); err != nil {
		t.Fatal(err)
	}
	// File rows are bottom-up: bottom row 1,2,3 then top row 4,5,6.
	for _, v := range []float32{1, 2, 3, 4, 5, 6} {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], math.Float32bits(v))
		if _, err := f.Write(b[:]); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	img, err := ReadPFM(path)
	if err != nil {
		t.Fatal(err)
	}
	if img.Color || img.Width != 3 || img.Height != 2 {
		t.Fatalf("unexpected geometry: %+v", img)
	}
	for x, want := range []uint32{math.Float32bits(4), math.Float32bits(5), math.Float32bits(6)} {
		if got := img.Bits(x, 0, 0); got != want {
			t.Fatalf("top row x=%d: got %#08x want %#08x", x, got, want)
		}
	}
}
