package overlay

import (
	"image"
	"image/color"
	"testing"
)

func TestDrawTextSetsPixels(t *testing.T) {
	canvas := image.NewRGBA(image.Rect(0, 0, 80, 20))
	DrawText(canvas, 2, 6, 1, "TOP", color.RGBA{R: 255, A: 255})
	found := false
	b := canvas.Bounds()
	for y := b.Min.Y; y < b.Max.Y && !found; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if canvas.RGBAAt(x, y).R == 255 {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("text rendered no pixels")
	}
	if TextWidth("TOP", 1) != 18 {
		t.Fatalf("unexpected text width %d", TextWidth("TOP", 1))
	}
}

func TestArrowAndTint(t *testing.T) {
	canvas := image.NewRGBA(image.Rect(0, 0, 40, 40))
	Arrow(canvas, 20, 4, 10, 12, true, color.RGBA{G: 255, A: 255})
	if canvas.RGBAAt(20, 4).G != 255 {
		t.Fatal("arrow apex missing")
	}
	Tint(canvas, image.Rect(0, 0, 5, 5), color.RGBA{R: 255, A: 255}, 1)
	if canvas.RGBAAt(2, 2).R != 255 {
		t.Fatal("tint not applied")
	}
}
