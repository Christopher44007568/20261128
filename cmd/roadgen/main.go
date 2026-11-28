package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"roadgen/internal/road"
)

type route struct {
	name   string
	closed bool
	pts    []road.Vec3
}

// switchbackRoute is an open mountain road with two tight hairpins, the worst
// case for face flipping and superelevation runout.
func switchbackRoute() []road.Vec3 {
	return []road.Vec3{
		road.V(0, 0, 0),
		road.V(30, 5, 2),
		road.V(55, 25, 6),
		road.V(50, 55, 10),
		road.V(25, 65, 12),
		road.V(5, 58, 14),
		road.V(0, 35, 17),
		road.V(20, 22, 20),
		road.V(48, 28, 23),
		road.V(60, 50, 26),
		road.V(52, 78, 29),
		road.V(25, 88, 32),
	}
}

// loopRoute is a closed lumpy circuit whose last control point joins the first.
func loopRoute() []road.Vec3 {
	return []road.Vec3{
		road.V(0, 0, 0),
		road.V(45, -10, 3),
		road.V(80, 15, 6),
		road.V(95, 55, 4),
		road.V(70, 90, 2),
		road.V(30, 95, 5),
		road.V(-10, 70, 8),
		road.V(-15, 30, 5),
	}
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	routes := []route{
		{name: "switchback", closed: false, pts: switchbackRoute()},
		{name: "loop", closed: true, pts: loopRoute()},
	}
	for _, rt := range routes {
		if err := buildRoute(outDir, rt); err != nil {
			log.Fatalf("route %s: %v", rt.name, err)
		}
	}
	fmt.Println("all artifacts written to", outDir)
}

func buildRoute(outDir string, rt route) error {
	const (
		stations    = 240
		perSegment  = 40
		halfWidth   = 4.0
		shoulder    = 1.5
		thickness   = 0.6
		pixelMeters = 0.25
	)
	spline := &road.Spline{Pts: rt.pts, Closed: rt.closed}
	sampled := spline.Sample(stations, perSegment)
	frames := road.BuildFrames(sampled, rt.closed)

	cfg := road.BankConfig{
		MaxBank:    road.Rad(12),
		FullCurveK: 1.0 / 18.0,
		NeutralK:   1.0 / 120.0,
		SlewRate:   road.Rad(12) / 40.0, // 12 degrees over a 40 m runout
	}
	total := sampled[len(sampled)-1].S
	banks := road.Superelevation(sampled, frames, total, cfg, rt.closed)
	profile := road.DefaultProfile(halfWidth, shoulder, thickness)
	mesh := road.BuildMesh(frames, banks, profile, thickness, rt.closed)

	if err := writeOBJ(filepath.Join(outDir, rt.name+"_road.obj"), mesh); err != nil {
		return err
	}
	return writeRaster(outDir, rt, mesh, pixelMeters)
}
