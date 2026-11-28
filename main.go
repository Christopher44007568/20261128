package main

import (
	"fmt"
	"os"
	"runtime"
	"sync"
)

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal(err)
	}

	const gridN = 96
	fmt.Printf("building %d^3 synthetic density volume (smoke layer + internal structures)...\n", gridN)
	vol := NewSyntheticVolume(gridN)

	const size = 540
	step := 0.0125
	tf := TwoLayerTF{}

	fmt.Println("rendering raw density (maximum-intensity projection)...")
	raw := RenderMIP(vol, size, size, step)
	if err := titledPanel(raw, "RAW SCALAR DENSITY (MIP)", outDir+"/01_raw_density.png"); err != nil {
		fatal(err)
	}

	fmt.Println("rendering two-layer transfer function plot...")
	if err := PlotTransferFunction(outDir + "/02_transfer_function.png"); err != nil {
		fatal(err)
	}

	fmt.Println("rendering front-to-back alpha integral with step-length correction...")
	result := RenderParallel(vol, tf, RenderOptions{Width: size, Height: size, Step: step, Mode: AlphaCorrected, Background: true, Jitter: true})
	if err := titledPanel(result, "DVR: FRONT-TO-BACK ALPHA INTEGRATION", outDir+"/03_dvr_result.png"); err != nil {
		fatal(err)
	}

	fmt.Println("rendering corrected vs naive step-size comparison panel...")
	if err := PanelCompare(vol, outDir+"/04_step_size_comparison.png"); err != nil {
		fatal(err)
	}

	report := VerifyUniform() + VerifyStepConvergence(vol)
	fmt.Println()
	fmt.Print(report)
	if err := os.WriteFile(outDir+"/verification_report.txt", []byte(report), 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("\nwrote outputs to %s/\n", outDir)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// RenderParallel is Render with rows distributed across GOMAXPROCS workers.
func RenderParallel(vol *Volume, tf TwoLayerTF, opt RenderOptions) *imageRGBA {
	img := newImageRGBA(opt.Width, opt.Height)
	cam := NewCamera()
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	rows := make(chan int, opt.Height)
	for y := 0; y < opt.Height; y++ {
		rows <- y
	}
	close(rows)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for py := range rows {
				v := 1 - 2*(float64(py)+0.5)/float64(opt.Height)
				for px := 0; px < opt.Width; px++ {
					u := 2*(float64(px)+0.5)/float64(opt.Width) - 1
					ray := cam.RayAt(u, v)
					offset := 0.0
					if opt.Jitter {
						offset = rayPhase(px, py) * opt.Step
					}
					color := marchFrom(vol, tf, ray, opt.Step, opt.Mode, offset)
					if opt.Background {
						bg := backgroundAt(u, v)
						color = Color{Vec3: color.Vec3.Add(bg.Scale(1 - color.A)), A: color.A}
					}
					img.set(px, py, color)
				}
			}
		}()
	}
	wg.Wait()
	return img
}

// titledPanel places a render under a dark title bar and saves the PNG.
func titledPanel(src *imageRGBA, title, path string) error {
	const titleH = 36
	c := NewCanvas(src.W, src.H+titleH)
	c.Fill(Vec3{0.02, 0.023, 0.03})
	c.DrawText(16, 12, 2, title, Vec3{0.92, 0.94, 0.97})
	blit(c, src, 0, titleH)
	return c.SavePNG(path)
}
