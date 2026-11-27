package main

import (
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

const (
	W = 640
	H = 360
)

const outDir = "artifacts"

func main() {
	frames := []struct {
		name   string
		lightX float64
	}{
		// 灯完全在柱子左侧，无遮挡
		{"frame1_unoccluded.png", 180},
		// 灯心贴着柱子左边缘，右半边光盘被柱体吞掉：半遮挡
		{"frame2_half_occluded.png", pillarX0},
		// 灯心位于柱子中线，整个光盘在柱后：完全遮挡
		{"frame3_fully_occluded.png", (pillarX0 + pillarX1) / 2},
		// 演示连续淡出：灯心已移出左边界，只剩小半边光盘在画面内，
		// 发射能量随可见面积连续减小，条纹随之变短变暗而非突变消失
		{"frame4_edge_fade.png", -lightR + 4},
	}
	for _, fr := range frames {
		img, occ := renderScene(fr.lightX)
		out := applyStreak(img, occ)
		path := filepath.Join(outDir, fr.name)
		if err := savePNG(path, out); err != nil {
			log.Fatal(err)
		}
		log.Printf("wrote %s", path)
	}
}

// tone 映射：HDR -> LDR，Reinhard 变体 + gamma 2.2
func tone(v float64) uint8 {
	if v < 0 {
		v = 0
	}
	v = 1 - math.Exp(-v*1.1)
	v = math.Pow(v, 1.0/2.2)
	if v > 1 {
		v = 1
	}
	return uint8(v*255 + 0.5)
}

func savePNG(path string, f *fimg) error {
	img := image.NewNRGBA(image.Rect(0, 0, W, H))
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			s := (y*W + x) * 3
			d := img.PixOffset(x, y)
			img.Pix[d+0] = tone(f.px[s+0])
			img.Pix[d+1] = tone(f.px[s+1])
			img.Pix[d+2] = tone(f.px[s+2])
			img.Pix[d+3] = 255
		}
	}
	fp, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fp.Close()
	return png.Encode(fp, img)
}
