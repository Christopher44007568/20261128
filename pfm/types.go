package pfm

import "math"

// ColorOrder records how rows are laid out in the file.
type ColorOrder int

const (
	// Grayscale is a single float per pixel.
	Grayscale ColorOrder = 1
	// RGB stores three floats per pixel, red first.
	RGB ColorOrder = 3
)

// Image holds an HDR raster in a normalized canonical layout.
//
// Pix stores row 0 (the visual top row) first. Pixel (x, y) starts at
// Pix[(y*Width+x)*Channels]. RGB order is always R, G, B. The stored values
// are the physical scene values: the PFM scale factor has already been
// applied, NaN pixels are preserved as NaN and highlights (>1) are kept at
// their full magnitude instead of being clipped.
type Image struct {
	Width    int
	Height   int
	Channels ColorOrder
	Pix      []float32
}

// FloatAt returns the physical value of channel c at (x, y).
func (im *Image) FloatAt(x, y, c int) float32 {
	return im.Pix[(y*im.Width+x)*int(im.Channels)+c]
}

// SetFloatAt writes channel c at (x, y) without any clamping.
func (im *Image) SetFloatAt(x, y, c int, v float32) {
	im.Pix[(y*im.Width+x)*int(im.Channels)+c] = v
}

// IsNaN reports whether every channel of pixel (x, y) is NaN.
func (im *Image) IsNaN(x, y int) bool {
	base := (y*im.Width + x) * int(im.Channels)
	for c := 0; c < int(im.Channels); c++ {
		if !math.IsNaN(float64(im.Pix[base+c])) {
			return false
		}
	}
	return true
}

// Clone returns a deep copy.
func (im *Image) Clone() *Image {
	pix := make([]float32, len(im.Pix))
	copy(pix, im.Pix)
	return &Image{Width: im.Width, Height: im.Height, Channels: im.Channels, Pix: pix}
}

// NewRGB allocates an RGB HDR image initialized to zero.
func NewRGB(width, height int) *Image {
	return &Image{
		Width:    width,
		Height:   height,
		Channels: RGB,
		Pix:      make([]float32, width*height*3),
	}
}

// NewGray allocates a grayscale HDR image initialized to zero.
func NewGray(width, height int) *Image {
	return &Image{
		Width:    width,
		Height:   height,
		Channels: Grayscale,
		Pix:      make([]float32, width*height),
	}
}
