package main

import (
	"encoding/json"
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"

	"ssrgo/internal/ssr"
)

const (
	heroW, heroH = 880, 550
	seqW, seqH   = 640, 400
)

type frameSummary struct {
	Frame           int     `json:"frame"`
	CameraX         float64 `json:"cameraX"`
	CameraZ         float64 `json:"cameraZ"`
	TotalReflective int     `json:"totalReflective"`
	SSRHit          int     `json:"ssrHit"`
	OffScreen       int     `json:"offScreen"`
	ThicknessGuard  int     `json:"thicknessGuard"`
	RayBudget       int     `json:"rayBudget"`
	BehindCamera    int     `json:"behindCamera"`
	HitRatio        float64 `json:"hitRatio"`
	FallbackRatio   float64 `json:"fallbackRatio"`
	MeanConfidence  float64 `json:"meanConfidence"`
}

type summary struct {
	Title       string         `json:"title"`
	Thickness   float64        `json:"thicknessViewUnits"`
	MaxSteps    int            `json:"maxSteps"`
	Sequence    []frameSummary `json:"sequence"`
	SequenceGIF string         `json:"sequenceGif"`
}

func main() {
	out := "artifacts"
	seqDir := filepath.Join(out, "seq")
	must(os.MkdirAll(seqDir, 0o755))

	scene := ssr.DefaultScene()
	cfg := ssr.DefaultMarchConfig()
	path := ssr.DefaultCameraPath()
	hero := ssr.HeroCamera()

	// Hero stills at higher resolution.
	heroCam := ssr.NewCamera(hero.Eye, hero.Target, 1.05, float64(heroW)/float64(heroH))
	frameOn := ssr.RenderFrame(scene, heroCam, heroW, heroH, ssr.RenderOptions{EnableSSR: true, Frame: 0, Cfg: cfg})
	frameOff := ssr.RenderFrame(scene, heroCam, heroW, heroH, ssr.RenderOptions{EnableSSR: false, Frame: 0, Cfg: cfg})

	savePNG(filepath.Join(out, "ssr_composite.png"), annotateComposite(frameOn))
	savePNG(filepath.Join(out, "ssr_reflection.png"), annotateReflection(ssr.ReflectionView(frameOn)))
	savePNG(filepath.Join(out, "ssr_mask.png"), annotateMaskImage(ssr.MaskView(frameOn)))
	savePNG(filepath.Join(out, "ssr_confidence.png"), annotateConfImage(ssr.ConfidenceView(frameOn)))
	savePNG(filepath.Join(out, "ssr_env_only.png"), annotateEnvOnly(ssr.ImageFromBuffer(frameOff.EnvOnly, heroW, heroH)))
	savePNG(filepath.Join(out, "ssr_compare.png"), compareStrip(frameOn, frameOff))
	savePNG(filepath.Join(out, "camera_path.png"), ssr.CameraPathDiagram(path, heroW, heroH))

	sum := summary{
		Title:       "screen space reflection fallback study",
		Thickness:   cfg.Thickness,
		MaxSteps:    cfg.MaxSteps,
		SequenceGIF: "seq/composite.gif",
	}
	var gifFrames []*image.Paletted
	var delays []int

	for k, cp := range path {
		cam := ssr.NewCamera(cp.Eye, cp.Target, 1.05, float64(seqW)/float64(seqH))
		fr := ssr.RenderFrame(scene, cam, seqW, seqH, ssr.RenderOptions{EnableSSR: true, Frame: k, Cfg: cfg})
		st := ssr.ComputeStats(fr)

		confSum := 0.0
		confCount := 0
		for i, reason := range fr.MaskReason {
			if reason != ssr.FallbackNonReflect {
				confSum += fr.Confidence[i]
				confCount++
			}
		}
		mean := 0.0
		if confCount > 0 {
			mean = confSum / float64(confCount)
		}
		total := st.TotalReflective
		sum.Sequence = append(sum.Sequence, frameSummary{
			Frame: k, CameraX: cp.Eye.X, CameraZ: cp.Eye.Z,
			TotalReflective: total, SSRHit: st.Hits, OffScreen: st.OffScreen,
			ThicknessGuard: st.Thickness, RayBudget: st.MaxSteps, BehindCamera: st.BehindCam,
			HitRatio: ratio(st.Hits, total), FallbackRatio: ratio(total-st.Hits, total),
			MeanConfidence: mean,
		})

		base := fmtFrame(fr, k)
		savePNG(filepath.Join(seqDir, frameName(k, "composite.png")), base)
		savePNG(filepath.Join(seqDir, frameName(k, "mask.png")), ssr.MaskView(fr))
		savePNG(filepath.Join(seqDir, frameName(k, "reflection.png")), ssr.ReflectionView(fr))
		savePNG(filepath.Join(seqDir, frameName(k, "confidence.png")), ssr.ConfidenceView(fr))

		gifFrames = append(gifFrames, toPaletted(downscale(base)))
		delays = append(delays, 18)
	}

	writeJSON(filepath.Join(out, "summary.json"), sum)
	writeGIF(filepath.Join(seqDir, "composite.gif"), gifFrames, delays)
	writeViewer(out)
	writeREADME(out)
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

func frameName(k int, suffix string) string {
	return "frame_" + pad(k) + "_" + suffix
}

func pad(k int) string {
	if k < 10 {
		return "0" + itoa(k)
	}
	return itoa(k)
}

func itoa(k int) string {
	if k == 0 {
		return "0"
	}
	b := []byte{}
	for k > 0 {
		b = append([]byte{byte('0' + k%10)}, b...)
		k /= 10
	}
	return string(b)
}

func savePNG(path string, img image.Image) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(png.Encode(f, img))
}

func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	must(err)
	must(os.WriteFile(path, b, 0o644))
}

func writeGIF(path string, frames []*image.Paletted, delays []int) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(gif.EncodeAll(f, &gif.GIF{Image: frames, Delay: delays, LoopCount: 0}))
}

func toPaletted(src image.Image) *image.Paletted {
	pm := image.NewPaletted(src.Bounds(), palette.Plan9)
	draw.FloydSteinberg.Draw(pm, src.Bounds(), src, src.Bounds().Min)
	return pm
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
