package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func toRGBA(c Vec3) color.RGBA {
	clamp := func(x float32) uint8 {
		if x < 0 {
			x = 0
		}
		if x > 1 {
			x = 1
		}
		return uint8(x*255 + 0.5)
	}
	return color.RGBA{clamp(c.X), clamp(c.Y), clamp(c.Z), 255}
}

// SaveFramebuffer writes the color buffer as a PNG.
func SaveFramebuffer(fb *Framebuffer, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, fb.W, fb.H))
	for y := 0; y < fb.H; y++ {
		for x := 0; x < fb.W; x++ {
			img.SetRGBA(x, y, toRGBA(fb.Color[y*fb.W+x]))
		}
	}
	return writePNG(img, path)
}

// SaveLayout renders the atlas: shadow depth as grayscale, slot borders in
// the owning light's color, conflict texels in bright red.
func (a *Atlas) SaveLayout(path string, lights []Light) error {
	img := image.NewRGBA(image.Rect(0, 0, a.W, a.H))
	for y := 0; y < a.H; y++ {
		for x := 0; x < a.W; x++ {
			idx := y*a.W + x
			switch a.Owner[idx] {
			case OwnerFree:
				img.SetRGBA(x, y, color.RGBA{28, 28, 34, 255})
			case OwnerConflict:
				img.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
			default:
				g := uint8(a.Depth[idx]*255 + 0.5)
				img.SetRGBA(x, y, color.RGBA{g, g, g, 255})
			}
		}
	}
	for _, l := range lights {
		slot, ok := a.SlotOf(l.ID)
		if !ok || slot.Fallback {
			continue
		}
		drawRect(img, slot, toRGBA(l.Color))
	}
	return writePNG(img, path)
}

func drawRect(img *image.RGBA, s Slot, c color.RGBA) {
	for k := 0; k < 2; k++ {
		for x := s.X; x < s.X+s.W; x++ {
			img.SetRGBA(x, s.Y+k, c)
			img.SetRGBA(x, s.Y+s.H-1-k, c)
		}
		for y := s.Y; y < s.Y+s.H; y++ {
			img.SetRGBA(s.X+k, y, c)
			img.SetRGBA(s.X+s.W-1-k, y, c)
		}
	}
}

// SaveSlot extracts one light's slot from the atlas as a grayscale PNG —
// this is where cross-contamination from a foreign light becomes visible.
func (a *Atlas) SaveSlot(lightID int, path string) error {
	slot, ok := a.SlotOf(lightID)
	if !ok || slot.Fallback {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, slot.W, slot.H))
	for y := 0; y < slot.H; y++ {
		for x := 0; x < slot.W; x++ {
			idx := (slot.Y+y)*a.W + slot.X + x
			if a.Owner[idx] == OwnerConflict {
				img.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
				continue
			}
			g := uint8(a.Depth[idx]*255 + 0.5)
			img.SetRGBA(x, y, color.RGBA{g, g, g, 255})
		}
	}
	return writePNG(img, path)
}

func writePNG(img *image.RGBA, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
