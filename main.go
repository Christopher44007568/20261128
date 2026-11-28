package main

import (
	"fmt"
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"log"
	"os"
	"path/filepath"
)

const (
	mapSize     = 768
	cascadeN    = 3
	frameW      = 720
	frameH      = 420
	lambdaSplit = 0.55
)

func main() {
	outDir := "artifacts"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	tris := buildScene()
	casters := casterTriangles(tris)
	casterBounds := casterSceneBounds()
	lightDir := sunDirection(145, 12) // low 12-degree sun
	cam := Camera{
		Eye:    Vec3{0, 7, 42},
		Yaw:    0,
		Pitch:  -0.18,
		Fovy:   55 * 3.141592653589793 / 180,
		Aspect: float64(frameW) / frameH,
		Near:   0.5,
		Far:    90,
	}

	// ---------- stabilized reference frame ----------
	cascades := BuildCascades(cam, lightDir, casterBounds, mapSize, cascadeN, lambdaSplit, true)
	for _, c := range cascades {
		RenderShadowMap(c, casters, mapSize)
	}
	fb := RenderFrame(cam, lightDir, cascades, tris, frameW, frameH)

	// ---------- individual shadow maps ----------
	for _, c := range cascades {
		img, _, _ := shadowMapImage(c.ShadowMap)
		path := filepath.Join(outDir, fmt.Sprintf("shadow_cascade%d.png", c.Index+1))
		if err := writePNG(path, img); err != nil {
			log.Fatal(err)
		}
	}

	// ---------- cross-cascade comparison figure ----------
	naive := BuildCascades(cam, lightDir, casterBounds, mapSize, cascadeN, lambdaSplit, false)
	for _, c := range naive {
		RenderShadowMap(c, casters, mapSize)
	}
	naiveFB := RenderFrame(cam, lightDir, naive, tris, frameW, frameH)

	panels := [4]image.Image{
		fb.RGBA(),
		overlayCascades(fb),
		hardSeamImage(cam, lightDir, cascades, tris, frameW, frameH).RGBA(),
		nil,
	}
	diffImg, diffPixels := edgeDifference(fb, naiveFB)
	panels[3] = diffImg

	grid := composeGrid(panels, frameW, frameH, 12)
	for i, tint := range cascadeTint {
		drawLegend(grid, 18+i*22, frameH+2*12+frameH-18, tint)
	}
	if err := writePNG(filepath.Join(outDir, "cascade_comparison.png"), grid); err != nil {
		log.Fatal(err)
	}

	hardFB := hardSeamImage(cam, lightDir, cascades, tris, frameW, frameH)
	reportMetrics(cam, lightDir, casterBounds, tris, casters, cascades, fb, hardFB, naiveFB, diffPixels)

	if err := writeMotionGIF(filepath.Join(outDir, "stability_motion.gif"), cam, lightDir, casterBounds, tris, casters); err != nil {
		log.Fatal(err)
	}
	fmt.Println("done; see artifacts/")
}

func reportMetrics(cam Camera, lightDir Vec3, bounds AABB, tris, casters []Tri, cascades []*Cascade, stable, hard, naive *FrameBuffer, diffPixels int) {
	seamFused := seamMetric(stable)
	seamHard := seamMetric(hard)

	f, err := os.Create(filepath.Join("artifacts", "metrics.txt"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	fmt.Fprintln(f, "cascade shadow metrics (low-angle sun, long wall)")
	fmt.Fprintf(f, "sun elevation 12 deg, shadow map %d px, %d cascades\n\n", mapSize, cascadeN)
	for _, c := range cascades {
		density := 1 / c.TexelWorld
		fmt.Fprintf(f, "cascade %d: split %.2f..%.2f m  texel=%.4f m  density=%.2f texels/m  pcfRadius=%.4f m  lightRange=%.1f m\n",
			c.Index+1, c.SplitNear, c.SplitFar, c.TexelWorld, density, c.PCFRadius, c.DepthWorld)
	}
	fmt.Fprintf(f, "\ntexel density ratio near/far = %.2fx (should increase toward camera)\n",
		cascades[2].TexelWorld/cascades[0].TexelWorld)
	fmt.Fprintf(f, "seam luminance discontinuity: fused=%.5f hard=%.5f (lower is better)\n", seamFused, seamHard)
	fmt.Fprintf(f, "stabilized vs naive differing pixels at sample frame: %d / %d\n", diffPixels, frameW*frameH)

	// Shimmer audit: at each sub-texel pose compare the stabilized and naive
	// light frusta. Geometry motion is shared, so the residual isolates the
	// texel-grid swimming that stabilization removes.
	totalMismatch, totalPixels := 0, 0
	frames := 6
	for k := 0; k <= frames; k++ {
		move := cam
		move.Eye.X = cam.Eye.X + float64(k)*cascades[0].TexelWorld*0.4
		cs := BuildCascades(move, lightDir, bounds, mapSize, cascadeN, lambdaSplit, true)
		cn := BuildCascades(move, lightDir, bounds, mapSize, cascadeN, lambdaSplit, false)
		for _, c := range cs {
			RenderShadowMap(c, casters, mapSize)
		}
		for _, c := range cn {
			RenderShadowMap(c, casters, mapSize)
		}
		s := RenderFrame(move, lightDir, cs, tris, frameW, frameH)
		n := RenderFrame(move, lightDir, cn, tris, frameW, frameH)
		_, diff := edgeDifference(s, n)
		totalMismatch += diff
		totalPixels += frameW * frameH
	}
	fmt.Fprintf(f, "same-pose stabilized-vs-naive shadow mismatch over %d sub-texel poses: %d / %d (%.3f%%)\n",
		frames+1, totalMismatch, totalPixels, 100*float64(totalMismatch)/float64(totalPixels))
	fmt.Fprintln(f, "naive frustum drifts each frame; the snapped frustum keeps the texel grid fixed.")
}

// writeMotionGIF renders a side-by-side stabilized/naive sequence while the
// camera strafes, making residual vs un-stabilized edge jitter directly visible.
func writeMotionGIF(path string, cam Camera, lightDir Vec3, bounds AABB, tris, casters []Tri) error {
	gw, gh := 360, 210
	frames := 10
	var g gif.GIF
	for k := 0; k < frames; k++ {
		move := cam
		move.Eye.X = cam.Eye.X + float64(k)*0.02

		cs := BuildCascades(move, lightDir, bounds, mapSize, cascadeN, lambdaSplit, true)
		cn := BuildCascades(move, lightDir, bounds, mapSize, cascadeN, lambdaSplit, false)
		for _, c := range cs {
			RenderShadowMap(c, casters, mapSize)
		}
		for _, c := range cn {
			RenderShadowMap(c, casters, mapSize)
		}
		s := RenderFrame(move, lightDir, cs, tris, gw, gh).RGBA()
		n := RenderFrame(move, lightDir, cn, tris, gw, gh).RGBA()

		pair := image.NewRGBA(image.Rect(0, 0, gw*2+8, gh))
		draw.Draw(pair, image.Rect(0, 0, gw, gh), s, image.Point{}, draw.Over)
		draw.Draw(pair, image.Rect(gw+8, 0, gw*2+8, gh), n, image.Point{}, draw.Over)

		pal := image.NewPaletted(pair.Bounds(), palette.Plan9)
		draw.Draw(pal, pair.Bounds(), pair, image.Point{}, draw.Over)
		g.Image = append(g.Image, pal)
		g.Delay = append(g.Delay, 12)
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return gif.EncodeAll(file, &g)
}
