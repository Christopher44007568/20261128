package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

type frameReport struct {
	Frame         int     `json:"frame"`
	State         string  `json:"state"`
	CameraMoved   bool    `json:"camera_moved"`
	VisibleChunks int     `json:"visible_chunks"`
	CacheHits     int     `json:"cache_hits"`
	CacheMisses   int     `json:"cache_misses"`
	HitRate       float64 `json:"hit_rate"`
	SessionRate   float64 `json:"session_hit_rate"`
	FallbackRate  float64 `json:"fallback_pixel_rate"`
	Resident      [4]int  `json:"resident_by_lod"`
}

func main() {
	outDir := flag.String("out", "renders", "directory for PNG frames")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal("create output directory: %v", err)
	}

	fmt.Println("building 128^3 synthetic medical volume and 4-level pyramid...")
	volume := generatePhantom(BaseDim)
	pyramid := buildPyramid(volume, MaxLevel+1)
	stream := NewChunkStream(pyramid)

	cam1 := Camera{Center: Vec3{0.50, 0.50, 0.5664}, Zoom: 1.65}
	keys1 := cam1.VisibleKeys(pyramid, 0)
	reports := make([]frameReport, 0, 4)
	frames := make([]*image.RGBA, 0, 4)

	frame1 := FrameInfo{
		Number:  1,
		Total:   4,
		State:   "UNLOADED",
		Caption: "ROOT PROXY ONLY. EVERY MISS RESOLVES TO THE PARENT LOD, NOT A BLACK TILE.",
		Camera:  cam1,
		Report:  stream.RequestView(cam1, 0),
	}
	frame1.Session = stream.SessionHitRate()
	img1, st1 := RenderFrame(stream, frame1)
	saveFrame(*outDir, "01_unloaded.png", img1)
	frames = append(frames, img1)
	reports = append(reports, makeReport(stream, frame1, st1))

	stream.LoadAllLevel(2)
	stream.LoadAllLevel(1)
	stream.LoadNearest(keys1, cam1.Center, 14)

	frame2 := FrameInfo{
		Number:  2,
		Total:   4,
		State:   "PARTIAL",
		Caption: "COARSE LEVELS RESIDENT. FINE CHUNKS ARRIVE NEAREST-FIRST AND ARE STITCHED.",
		Camera:  cam1,
		Report:  stream.RequestView(cam1, 0),
	}
	frame2.Session = stream.SessionHitRate()
	img2, st2 := RenderFrame(stream, frame2)
	saveFrame(*outDir, "02_partial.png", img2)
	frames = append(frames, img2)
	reports = append(reports, makeReport(stream, frame2, st2))

	stream.LoadNearest(keys1, cam1.Center, len(keys1))

	frame3 := FrameInfo{
		Number:  3,
		Total:   4,
		State:   "COMPLETE",
		Caption: "ALL VISIBLE L0 CHUNKS RESIDENT. HALO AND 3-VOXEL SEAM BLEND KEEP DENSITY CONTINUOUS.",
		Camera:  cam1,
		Report:  stream.RequestView(cam1, 0),
	}
	frame3.Session = stream.SessionHitRate()
	img3, st3 := RenderFrame(stream, frame3)
	saveFrame(*outDir, "03_complete.png", img3)
	frames = append(frames, img3)
	reports = append(reports, makeReport(stream, frame3, st3))

	cam2 := Camera{Center: Vec3{0.585, 0.565, 0.5664}, Zoom: 1.65}
	frame4 := FrameInfo{
		Number:  4,
		Total:   4,
		State:   "MOVED",
		Caption: "CAMERA PANNED. OVERLAPPING CHUNKS HIT; NEW TILES FALL BACK SMOOTHLY.",
		Camera:  cam2,
		Report:  stream.RequestView(cam2, 0),
		Moved:   true,
	}
	frame4.Session = stream.SessionHitRate()
	img4, st4 := RenderFrame(stream, frame4)
	saveFrame(*outDir, "04_camera_moved.png", img4)
	frames = append(frames, img4)
	reports = append(reports, makeReport(stream, frame4, st4))

	contact := contactSheet(frames)
	saveFrame(*outDir, "contact_sheet.png", contact)
	writeReport(*outDir, reports)

	fmt.Println("rendered frames:")
	for _, r := range reports {
		fmt.Printf("  frame %d %-8s hit %5.1f%%  fallback %5.1f%%  resident %v\n",
			r.Frame, r.State, r.HitRate*100, r.FallbackRate*100, r.Resident)
	}
	fmt.Printf("output: %s\n", *outDir)
}

func makeReport(stream *ChunkStream, info FrameInfo, stats RenderStats) frameReport {
	r := frameReport{
		Frame:         info.Number,
		State:         info.State,
		CameraMoved:   info.Moved,
		VisibleChunks: info.Report.Visible,
		CacheHits:     info.Report.Hits,
		CacheMisses:   info.Report.Misses,
		HitRate:       info.Report.HitRate(),
		SessionRate:   info.Session,
		FallbackRate:  stats.FallbackRate(),
	}
	for level := 0; level <= MaxLevel; level++ {
		r.Resident[level] = stream.Resident(level)
	}
	return r
}

func saveFrame(dir, name string, img *image.RGBA) {
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		fatal("create %s: %v", path, err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		fatal("encode %s: %v", path, err)
	}
	if err := f.Close(); err != nil {
		fatal("close %s: %v", path, err)
	}
}

func writeReport(dir string, reports []frameReport) {
	path := filepath.Join(dir, "report.json")
	data, err := json.MarshalIndent(reports, "", "  ")
	if err != nil {
		fatal("encode report: %v", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		fatal("write report: %v", err)
	}
}

func contactSheet(frames []*image.RGBA) *image.RGBA {
	const scale = 2
	cw := FrameWidth / scale
	ch := FrameHeight / scale
	cols := 2
	rows := (len(frames) + cols - 1) / cols
	dst := image.NewRGBA(image.Rect(0, 0, cw*cols, ch*rows))
	fillRect(dst, 0, 0, dst.Bounds().Dx(), dst.Bounds().Dy(), color.RGBA{6, 10, 15, 255})
	for i, src := range frames {
		ox := (i % cols) * cw
		oy := (i / cols) * ch
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				r, g, b := 0, 0, 0
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						c := src.RGBAAt(x*scale+dx, y*scale+dy)
						r += int(c.R)
						g += int(c.G)
						b += int(c.B)
					}
				}
				n := scale * scale
				dst.SetRGBA(ox+x, oy+y, color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), 255})
			}
		}
	}
	return dst
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
