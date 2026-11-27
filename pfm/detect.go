package pfm

import (
	"math"
	"strconv"
)

func parsePositiveInt(tok []byte) (int, error) {
	n, err := strconv.Atoi(string(tok))
	if err != nil || n <= 0 {
		return 0, err
	}
	return n, nil
}

func parseFloat(tok []byte) (float32, error) {
	v, err := strconv.ParseFloat(string(tok), 32)
	if err != nil {
		return 0, err
	}
	return float32(v), nil
}

// detectEndianness scores both byte orders against the raw payload. The
// correct interpretation should produce finite, plausible magnitudes; a
// swapped interpretation typically turns normal pixels into subnormal/tiny
// numbers or implausibly large magnitudes.
//
// NaN and Inf are deliberately excluded from the penalty: HDR inputs can
// legitimately carry NaN markers, and a byte swap even preserves IEEE NaN
// patterns often enough that counting them would mis-select the order.
func detectEndianness(raw []byte, headerLittle bool) (little bool, headerScore, swappedScore float64) {
	headerScore = endianScore(raw, headerLittle)
	swappedScore = endianScore(raw, !headerLittle)
	switch {
	case swappedScore < headerScore:
		return !headerLittle, headerScore, swappedScore
	default:
		return headerLittle, headerScore, swappedScore
	}
}

func endianScore(raw []byte, little bool) float64 {
	var score float64
	var finite int
	n := len(raw) / 4
	for i := 0; i < n; i++ {
		b := raw[i*4 : i*4+4]
		var u uint32
		if little {
			u = uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
		} else {
			u = uint32(b[3]) | uint32(b[2])<<8 | uint32(b[1])<<16 | uint32(b[0])<<24
		}
		f := math.Float32frombits(u)
		switch {
		case math.IsNaN(float64(f)) || math.IsInf(float64(f), 0):
			continue
		case f == 0:
			finite++
		case math.Abs(float64(f)) < 1e-9:
			score += 1 // subnormal/tiny: typical of swapped byte order.
			finite++
		case math.Abs(float64(f)) > 1e4:
			score += 1 // implausibly large radiance for an LDR-ish PFM.
			finite++
		default:
			finite++
		}
	}
	if finite == 0 {
		return 0
	}
	return score / float64(finite)
}

// detectRowOrder decides whether the parsed rows run top-down (and therefore
// must be reversed to reach the canonical top-row-first layout). The marker
// is an upward triangle: a correct top-down layout keeps it in the top band,
// while a bottom-up PFM presents the same upward triangle in the bottom band.
// Both bands are probed with the identical upward-triangle mask.
func detectRowOrder(im *Image) bool {
	g := DefaultMarker(im.Width, im.Height)
	top := templateContrast(im, g, 0)
	bottom := templateContrast(im, g, im.Height-g.BandHeight)
	return bottom > top
}

// templateContrast compares mean luminance inside and immediately outside a
// triangle template inside one band. NaN samples are skipped.
func templateContrast(im *Image, g MarkerGeometry, bandStart int) float64 {
	var inside, outside, inN, outN float64
	for local := 0; local < g.BandHeight; local++ {
		y := bandStart + local
		if y < 0 || y >= im.Height {
			continue
		}
		for x := 0; x < im.Width; x++ {
			l := luminanceSample(im, x, y)
			if math.IsNaN(l) {
				continue
			}
			if g.triangleAt(x, y, bandStart, true) {
				inside += l
				inN++
			} else {
				outside += l
				outN++
			}
		}
	}
	if inN == 0 || outN == 0 {
		return 0
	}
	return math.Abs(inside/inN - outside/outN)
}

func luminanceSample(im *Image, x, y int) float64 {
	base := (y*im.Width + x) * int(im.Channels)
	if im.Channels == Grayscale {
		return float64(im.Pix[base])
	}
	return float64(0.2126*im.Pix[base] + 0.7152*im.Pix[base+1] + 0.0722*im.Pix[base+2])
}

func flipRows(im *Image) {
	rowBytes := im.Width * int(im.Channels)
	buf := make([]float32, rowBytes)
	for y := 0; y < im.Height/2; y++ {
		opp := im.Height - 1 - y
		a := y * rowBytes
		b := opp * rowBytes
		copy(buf, im.Pix[a:a+rowBytes])
		copy(im.Pix[a:a+rowBytes], im.Pix[b:b+rowBytes])
		copy(im.Pix[b:b+rowBytes], buf)
	}
}
