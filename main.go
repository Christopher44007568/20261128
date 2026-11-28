package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"vtexcache/internal/vtex"
)

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	width := flag.Int("width", 1280, "scene width")
	height := flag.Int("height", 720, "scene height")
	flag.Parse()
	if err := run(*outDir, *width, *height); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(outDir string, width, height int) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	tex := vtex.DemoTexture()
	cache := vtex.NewCache(tex, 14*tex.PageBytes())
	renderer := vtex.NewTextureRenderer(tex)
	cameras := vtex.DemoCameras()
	labels := []string{"CACHED VIEW", "MISS / PARENT MIP", "ARRIVED / RECLAIMED"}

	cache.WarmPinned(parentKeys(tex))
	cache.Warm(vtex.VisiblePages(tex, cameras[0]))

	infos := make([]vtex.SceneInfo, 0, len(cameras))
	residency := make([]vtex.ResidencyFrame, 0, len(cameras))
	for frame, camera := range cameras {
		visible := vtex.VisiblePages(tex, camera)
		cache.BeginFrame(frame, labels[frame], visible)
		info := vtex.RenderScene(cache, renderer, tex, camera, width, height, frame, labels[frame])
		residency = append(residency, vtex.CaptureResidency(cache, tex, frame, labels[frame]))
		cache.EndFrame()
		infos = append(infos, info)
		name := filepath.Join(outDir, fmt.Sprintf("scene_frame_%02d.png", frame))
		if err := writePNG(name, info.Image); err != nil {
			return err
		}
		fmt.Printf("frame %d: exact=%d fallback=%d resident=%d/%d pages pending=%d\n",
			frame, countOutcome(info.Pages, vtex.Hit),
			countOutcome(info.Pages, vtex.MissFallback),
			info.Stats.ResidentPages, 14, info.Stats.PendingPages)
	}

	reports := cache.Frames()
	if err := writePNG(filepath.Join(outDir, "residency_blocks.png"),
		vtex.RenderResidency(residency)); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(outDir, "memory_curve.png"),
		vtex.RenderMemoryCurve(vtex.MemoryReportData{
			Samples:   cache.Samples(),
			Frames:    reports,
			Capacity:  cache.CapacityBytes(),
			Evictions: cache.Evictions(),
		})); err != nil {
		return err
	}

	audit := buildAudit(tex, cache, infos, reports)
	if err := writeTelemetry(outDir, tex, cache, infos, reports, residency, audit); err != nil {
		return err
	}
	fmt.Printf("evictions: %d\n", len(cache.Evictions()))
	fmt.Printf("audit: %s\n", audit.Summary())
	if !audit.Passed() {
		return fmt.Errorf("cache audit failed: %s", audit.Summary())
	}
	return nil
}

func parentKeys(tex vtex.Texture) []vtex.Key {
	var keys []vtex.Key
	for mip := 1; mip <= vtex.MaxMip; mip++ {
		nx, ny, _ := tex.PagesAt(mip)
		for y := 0; y < ny; y++ {
			for x := 0; x < nx; x++ {
				key, _ := tex.KeyAt(mip, x, y)
				keys = append(keys, key)
			}
		}
	}
	return keys
}

func countOutcome(pages []vtex.PageUse, outcome vtex.Outcome) int {
	n := 0
	for _, page := range pages {
		if page.Outcome == outcome {
			n++
		}
	}
	return n
}

func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
