package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
)

func main() {
	var (
		seed         = flag.Int64("seed", 42, "random seed")
		width        = flag.Int("w", 40, "grid width in cells")
		height       = flag.Int("h", 28, "grid height in cells")
		numPipes     = flag.Int("pipes", 8, "number of pipes to route")
		numWalls     = flag.Int("walls", 10, "number of random wall blocks")
		mode         = flag.String("mode", "spline", "routing render mode: ortho|spline")
		radius       = flag.Float64("radius", 0.3, "pipe body radius in cell units")
		connRad      = flag.Float64("conn-radius", 0.8, "connection (via) radius in cell units")
		branchProb   = flag.Float64("branch-prob", 0.6, "probability a new pipe tees onto an existing one")
		demoConflict = flag.Bool("demo-conflict", false, "add a naive straight pipe to demonstrate conflict highlighting")
		out          = flag.String("out", "network.svg", "output SVG file")
	)
	flag.Parse()
	if *mode != "ortho" && *mode != "spline" {
		fmt.Fprintln(os.Stderr, "mode must be ortho or spline")
		os.Exit(2)
	}

	rng := rand.New(rand.NewSource(*seed))
	world := NewWorld(*width, *height)
	world.AddRandomWalls(rng, *numWalls)

	net := NewNetwork(world)
	net.AddRandomPipes(rng, *numPipes, *radius, *connRad, *branchProb)

	if *demoConflict {
		if len(net.Pipes) > 0 {
			host := net.Pipes[0]
			mid := host.Cells[len(host.Cells)/2]
			net.ForceStraightPipe(Point{mid.X, 0}, Point{mid.X, *height - 1}, *radius, *connRad)
		}
	}

	net.DetectConflicts()
	if err := net.ValidateJoints(); err != nil {
		fmt.Fprintln(os.Stderr, "joint validation failed:", err)
		os.Exit(1)
	}

	if err := os.WriteFile(*out, []byte(net.RenderSVG(*mode)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write svg:", err)
		os.Exit(1)
	}

	joints := 0
	totalLen := 0
	for _, p := range net.Pipes {
		totalLen += len(p.Cells)
		if p.JointAt >= 0 {
			joints++
		}
	}
	fmt.Printf("routed %d pipes (%d cells total), %d tee joints, %d conflicts\n",
		len(net.Pipes), totalLen, joints, len(net.Conflicts))
	fmt.Println("wrote", *out)
}
