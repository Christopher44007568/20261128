package vtex

import (
	"fmt"
	"image"
	"image/color"
	"math"
)

type Camera struct {
	CenterU float64
	CenterV float64
	Width   float64
	Height  float64
	Name    string
}

func (c Camera) Bounds() (float64, float64, float64, float64) {
	return c.CenterU - c.Width/2,
		c.CenterV - c.Height/2,
		c.CenterU + c.Width/2,
		c.CenterV + c.Height/2
}

func DemoCameras() []Camera {
	return []Camera{
		{CenterU: 0.36, CenterV: 0.36, Width: 0.72, Height: 0.405, Name: "EXACT RESIDENT"},
		{CenterU: 0.64, CenterV: 0.60, Width: 0.72, Height: 0.405, Name: "NEW UV / PARENT MIP"},
		{CenterU: 0.64, CenterV: 0.60, Width: 0.72, Height: 0.405, Name: "NEW PAGES RESIDENT"},
	}
}

func VisiblePages(tex Texture, cam Camera) []Key {
	u0, v0, u1, v1 := cam.Bounds()
	nx, ny, _ := tex.PagesAt(0)
	x0 := maxInt(0, int(math.Floor(clamp01(u0)*float64(nx))))
	x1 := minInt(nx-1, int(math.Ceil(clamp01(u1)*float64(nx)))-1)
	y0 := maxInt(0, int(math.Floor(clamp01(v0)*float64(ny))))
	y1 := minInt(ny-1, int(math.Ceil(clamp01(v1)*float64(ny)))-1)
	var keys []Key
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			key, _ := tex.KeyAt(0, x, y)
			keys = append(keys, key)
		}
	}
	sortKeys(keys)
	return keys
}

type PageUse struct {
	Requested Key
	Used      Key
	Outcome   Outcome
}

type SceneInfo struct {
	Image  *image.RGBA
	Camera Camera
	Pages  []PageUse
	Stats  Stats
	Frame  int
	Label  string
}

func RenderScene(
	cache *Cache,
	renderer *TextureRenderer,
	tex Texture,
	cam Camera,
	width, height, frame int,
	label string,
) SceneInfo {
	visible := VisiblePages(tex, cam)
	uses := make(map[Key]RequestResult, len(visible))
	info := SceneInfo{
		Image:  image.NewRGBA(image.Rect(0, 0, width, height)),
		Camera: cam,
		Frame:  frame,
		Label:  label,
	}
	for _, key := range visible {
		result := cache.Request(key)
		uses[key] = result
		info.Pages = append(info.Pages, PageUse{
			Requested: key,
			Used:      result.Used,
			Outcome:   result.Outcome,
		})
	}

	u0, v0, _, _ := cam.Bounds()
	for sy := 0; sy < height; sy++ {
		v := clamp01(v0 + (float64(sy)+0.5)/float64(height)*cam.Height)
		py := minInt(tex.PagesY-1, int(v*float64(tex.PagesY)))
		for sx := 0; sx < width; sx++ {
			u := clamp01(u0 + (float64(sx)+0.5)/float64(width)*cam.Width)
			px := minInt(tex.PagesX-1, int(u*float64(tex.PagesX)))
			key, _ := tex.KeyAt(0, px, py)
			use := uses[key]
			used := use.Used
			if use.Outcome != Hit && use.Outcome != MissFallback {
				info.Image.SetRGBA(sx, sy, checkerColor(sx, sy))
				continue
			}
			c := renderer.Sample(used, u, v)
			ndx := (float64(sx)/float64(width) - 0.5) * 2
			ndy := (float64(sy)/float64(height) - 0.5) * 2
			vignette := 1 - 0.16*(ndx*ndx+ndy*ndy)
			sun := 1.035 - 0.055*ndx - 0.025*ndy
			info.Image.SetRGBA(sx, sy, scaleColor(c, vignette*sun))
		}
	}

	for _, key := range visible {
		if uses[key].Outcome != MissFallback {
			continue
		}
		rect := pageRect(tex, key, cam, width, height)
		blendRect(info.Image, rect, color.RGBA{R: 255, G: 184, B: 65, A: 255}, 0.075)
		strokeRect(info.Image, rect, 2, color.RGBA{R: 255, G: 184, B: 65, A: 255})
	}

	info.Stats = cache.Stats()
	drawSceneHUD(&info, width, height)
	return info
}

func drawSceneHUD(info *SceneInfo, width, height int) {
	panel := image.Rect(26, 24, 536, 154)
	blendRect(info.Image, panel, color.RGBA{R: 6, G: 13, B: 18, A: 255}, 0.72)
	strokeRect(info.Image, panel, 1, color.RGBA{R: 137, G: 224, B: 210, A: 255})
	DrawTextShadow(info.Image, 44, 40, "VIRTUAL TEXTURE CACHE", 3,
		color.RGBA{R: 230, G: 250, B: 245, A: 255}, color.RGBA{A: 255})
	DrawText(info.Image, 44, 68,
		fmt.Sprintf("FRAME %02d / %s", info.Frame, info.Label), 2,
		color.RGBA{R: 145, G: 219, B: 208, A: 255})

	exact, fallback, pending := 0, 0, 0
	for _, use := range info.Pages {
		switch use.Outcome {
		case Hit:
			exact++
		case MissFallback:
			fallback++
		}
	}
	pending = info.Stats.PendingPages
	line := fmt.Sprintf("EXACT %02d   PARENT %02d   PENDING %02d", exact, fallback, pending)
	DrawText(info.Image, 44, 96, line, 2, color.RGBA{R: 224, G: 219, B: 178, A: 255})
	resident := fmt.Sprintf("RESIDENT %02d PAGES   %d KB",
		info.Stats.ResidentPages, info.Stats.ResidentBytes/1024)
	DrawText(info.Image, 44, 122, resident, 2, color.RGBA{R: 177, G: 190, B: 201, A: 255})

	badge := fmt.Sprintf("FRAME %02d", info.Frame)
	bx := width - TextWidth(badge, 3) - 52
	badgePanel := image.Rect(bx-18, 28, width-26, 76)
	blendRect(info.Image, badgePanel, color.RGBA{R: 6, G: 13, B: 18, A: 255}, 0.58)
	DrawTextShadow(info.Image, bx, 40, badge, 3,
		color.RGBA{R: 237, G: 245, B: 240, A: 255}, color.RGBA{A: 255})

	legend := "AMBER OUTLINE = PARENT MIP FALLBACK"
	lw := TextWidth(legend, 2) + 34
	legendPanel := image.Rect(26, height-52, 26+lw, height-22)
	blendRect(info.Image, legendPanel, color.RGBA{R: 6, G: 13, B: 18, A: 255}, 0.66)
	DrawText(info.Image, 40, height-42, legend, 2,
		color.RGBA{R: 255, G: 196, B: 94, A: 255})
}

func pageRect(tex Texture, key Key, cam Camera, width, height int) image.Rectangle {
	nx, ny, _ := tex.PagesAt(key.Mip)
	u0, v0, _, _ := cam.Bounds()
	x0 := int((float64(key.X)/float64(nx) - u0) / cam.Width * float64(width))
	x1 := int((float64(key.X+1)/float64(nx) - u0) / cam.Width * float64(width))
	y0 := int((float64(key.Y)/float64(ny) - v0) / cam.Height * float64(height))
	y1 := int((float64(key.Y+1)/float64(ny) - v0) / cam.Height * float64(height))
	return image.Rect(x0, y0, x1, y1).Intersect(image.Rect(0, 0, width, height))
}

func checkerColor(x, y int) color.RGBA {
	if (x/16+y/16)%2 == 0 {
		return color.RGBA{R: 220, G: 45, B: 120, A: 255}
	}
	return color.RGBA{R: 35, G: 13, B: 24, A: 255}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
