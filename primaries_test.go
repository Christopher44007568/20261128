package shotpack

import (
	"math"
	"testing"
)

func TestSRGBAndP3MatricesRoundTrip(t *testing.T) {
	srgb := SRGBColorSpace()
	p3 := ColorSpace{
		Name:       "Display P3",
		Primaries:  "Display P3",
		WhitePoint: "D65",
		Transfer:   "srgb",
	}
	toP3, err := rgbTransform(srgb, p3)
	if err != nil {
		t.Fatal(err)
	}
	back, err := rgbTransform(p3, srgb)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip := multiplyMat3(back, toP3)
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			want := 0.0
			if row == col {
				want = 1
			}
			if math.Abs(roundTrip[row][col]-want) > 1e-10 {
				t.Fatalf("round trip matrix[%d][%d] = %g, want %g", row, col, roundTrip[row][col], want)
			}
		}
	}
}

func TestInvalidColorSpaceRejected(t *testing.T) {
	cases := []ColorSpace{
		{Name: "bad", Primaries: "ACEScg", WhitePoint: "D65", Transfer: "srgb"},
		{Name: "bad", Primaries: "BT.709", WhitePoint: "D50", Transfer: "srgb"},
		{Name: "bad", Primaries: "BT.709", WhitePoint: "D65", Transfer: "guess"},
	}
	for _, cs := range cases {
		if err := cs.Validate(); err == nil {
			t.Fatalf("accepted invalid color space: %#v", cs)
		}
	}
}
