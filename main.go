package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

func main() {
	seed := flag.Int64("seed", 42, "random seed (same seed => identical wall)")
	outDir := flag.String("out", "out", "output directory")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	cfg := Config{Width: 960, Height: 540, BrickW: 44, BrickH: 18, Mortar: 6}
	cx, cy := float64(cfg.Width)/2, float64(cfg.Height)/2

	// 1. Normal wall.
	normal := NewWall(cfg, *seed)
	write(RenderWall(normal, nil, 1, cx, cy, cfg.Width, cfg.Height,
		filepath.Join(*outDir, "wall_normal.png")))

	// 2. Partially collapsed wall (same seed, damage applied on top).
	collapsed := NewWall(cfg, *seed)
	holeX, holeY, holeR := float64(cfg.Width)*0.62, float64(cfg.Height)*0.40, 150.0
	rubble := collapsed.ApplyCollapse(*seed, holeX, holeY, holeR)
	write(RenderWall(collapsed, rubble, 1, cx, cy, cfg.Width, cfg.Height,
		filepath.Join(*outDir, "wall_collapsed.png")))

	// 3. Zoomed view centered on a mortar cross-joint.
	zoom := NewWall(cfg, *seed)
	jx := snapJoint(float64(cfg.Width)*0.35, cfg.Mortar, cfg.BrickW+cfg.Mortar)
	jy := snapJoint(float64(cfg.Height)*0.52, cfg.Mortar, cfg.BrickH+cfg.Mortar)
	write(RenderWall(zoom, nil, 4, jx, jy, 480, 360,
		filepath.Join(*outDir, "joint_zoom.png")))

	fmt.Printf("seed=%d -> %s/{wall_normal,wall_collapsed,joint_zoom}.png\n", *seed, *outDir)
}

// snapJoint rounds v to the nearest mortar-joint centerline for a repeating
// unit of mortar + pitch.
func snapJoint(v, mortar, pitch float64) float64 {
	k := math.Round((v - mortar) / pitch)
	return mortar + k*pitch - mortar/2
}

func write(err error) {
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
