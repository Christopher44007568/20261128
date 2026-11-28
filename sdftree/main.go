package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"time"
)

var traceCfg = TraceConfig{
	EpsAbs:   1e-4,
	EpsRel:   2e-4,
	MaxSteps: 512,
	TMax:     120,
}

func main() {
	segs := generateTree(20261128, 5)
	bvh := BuildBVH(segs)
	sc := &Scene{Tree: bvh, GroundY: 0, Ground: true}
	fmt.Printf("tree: %d segments, %d BVH nodes\n", len(segs), len(bvh.nodes))

	renderFull(sc)
	renderZoom(sc, segs)
	renderHeatmap(sc)
	renderInterior(sc, segs[0])
}

func fullCamera(sc *Scene, w, h int) Camera {
	box := sc.Tree.Bounds()
	c := box.Min.Add(box.Max).Mul(0.5)
	r := box.Max.Sub(box.Min).Len() * 0.5
	dir := V(1.0, 0.30, 1.35).Norm()
	from := c.Add(dir.Mul(r * 2.1))
	return NewCamera(from, c, V(0, 1, 0), 36, float64(w)/float64(h))
}

func beautyPixel(sc *Scene, shadows bool) func(ro, rd Vec3) Vec3 {
	return func(ro, rd Vec3) Vec3 {
		res := Trace(sc, ro, rd, traceCfg)
		if !res.Hit {
			return sky(rd)
		}
		p := ro.Add(rd.Mul(res.T))
		return shade(sc, p, Normal(sc, p), rd, shadows)
	}
}

func renderFull(sc *Scene) {
	w, h := 512, 384
	cam := fullCamera(sc, w, h)
	t0 := time.Now()
	img := renderImage(w, h, 2, cam, true, beautyPixel(sc, true))
	writePNG("tree_full.png", img)
	fmt.Printf("tree_full.png     %v\n", time.Since(t0).Round(time.Millisecond))
}

func renderZoom(sc *Scene, segs []Segment) {
	// Pick a slender peripheral branch for the close-up: thin enough
	// to stress the tracer, far from the trunk to keep the frame clean.
	pick := segs[len(segs)/3]
	bestScore := math.Inf(-1)
	for _, s := range segs {
		if s.R0 < 0.05 || s.R0 > 0.16 {
			continue
		}
		mid := s.A.Add(s.B).Mul(0.5)
		radial := math.Hypot(mid.X, mid.Z)
		score := radial - 4*math.Abs(s.R0-0.10)
		if score > bestScore {
			bestScore = score
			pick = s
		}
	}
	mid := pick.A.Add(pick.B).Mul(0.5)
	axis := pick.B.Sub(pick.A).Norm()
	out := V(mid.X, 0, mid.Z).Norm()
	side := axis.Cross(out).Norm()
	from := mid.Add(out.Mul(1.6)).Add(side.Mul(0.5)).Add(axis.Mul(0.3)).Add(V(0, 0.3, 0))
	w, h := 512, 512
	cam := NewCamera(from, mid, V(0, 1, 0), 32, float64(w)/float64(h))
	t0 := time.Now()
	img := renderImage(w, h, 2, cam, true, beautyPixel(sc, true))
	writePNG("branch_zoom.png", img)
	fmt.Printf("branch_zoom.png   %v (branch r0=%.3f)\n",
		time.Since(t0).Round(time.Millisecond), pick.R0)
}

func renderHeatmap(sc *Scene) {
	w, h := 512, 384
	cam := fullCamera(sc, w, h)
	const maxShow = 220.0
	t0 := time.Now()
	img := renderImage(w, h, 1, cam, false, func(ro, rd Vec3) Vec3 {
		res := Trace(sc, ro, rd, traceCfg)
		c := heatColor(float64(res.Steps) / maxShow)
		if !res.Hit {
			c = c.Mul(0.65)
		}
		return c
	})
	writePNG("heatmap.png", img)
	fmt.Printf("heatmap.png       %v\n", time.Since(t0).Round(time.Millisecond))
}

// renderInterior places the camera inside the trunk; the tracer
// must find the exit surface rather than reporting an instant miss.
// Color mixes diffuse shading with an exit-distance heatmap so the
// recovered exit-surface geometry is directly visible.
func renderInterior(sc *Scene, trunk Segment) {
	axis := trunk.B.Sub(trunk.A).Norm()
	base := trunk.A.Add(axis.Mul(trunk.B.Sub(trunk.A).Len() * 0.30))
	from := base.Add(V(1, 0, 0).Mul(trunk.R0 * 0.45))
	if sc.Dist(from) >= 0 {
		from = base // fallback: stay on the axis, definitely inside
	}
	to := trunk.A.Add(axis.Mul(trunk.B.Sub(trunk.A).Len() * 0.92))
	w, h := 512, 384
	cam := NewCamera(from, to, V(0, 1, 0), 70, float64(w)/float64(h))
	t0 := time.Now()
	img := renderImage(w, h, 2, cam, false, func(ro, rd Vec3) Vec3 {
		res := Trace(sc, ro, rd, traceCfg)
		if !res.Hit {
			return V(0, 0, 0)
		}
		p := ro.Add(rd.Mul(res.T))
		n := Normal(sc, p)
		if n.Dot(rd) > 0 {
			n = n.Mul(-1)
		}
		ncol := n.Mul(0.5).Add(V(0.5, 0.5, 0.5))
		ld := math.Log(1+res.T*6) / math.Log(1+6*2.5)
		return ncol.Mul(0.55).Add(heatColor(ld).Mul(0.45))
	})
	writePNG("interior_exit.png", img)
	fmt.Printf("interior_exit.png %v (camera SDF=%.4f)\n",
		time.Since(t0).Round(time.Millisecond), sc.Dist(from))
}

func writePNG(path string, img *image.RGBA) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
