// vegscatter scatters vegetation over a procedural terrain with slope,
// height, road-avoidance and density weights, renders PNG maps, and
// demonstrates incremental recomputation when a road moves.
package main

import (
	"flag"
	"fmt"
	"log"
	"math"

	"vegscatter/internal/render"
	"vegscatter/internal/road"
	"vegscatter/internal/scatter"
	"vegscatter/internal/terrain"
)

func buildRoad(size float64, offset float64) *road.Road {
	return road.New(7, 6,
		[2]float64{size * 0.05, size * 0.30 + offset},
		[2]float64{size * 0.35, size * 0.42 + offset},
		[2]float64{size * 0.60, size * 0.38 + offset},
		[2]float64{size * 0.80, size * 0.55 + offset},
		[2]float64{size * 0.96, size * 0.62 + offset},
	)
}

// validate checks the hard placement rules.
func validate(s *scatter.Scatterer, insts []scatter.Instance) (onWater, onRoad int) {
	for _, in := range insts {
		if s.Ter.IsWater(in.X, in.Y) {
			onWater++
		}
		if s.Road.OnRoad(in.X, in.Y) {
			onRoad++
		}
	}
	return
}

func main() {
	seed := flag.Int64("seed", 42, "world seed")
	size := flag.Float64("size", 512, "world size in world units")
	px := flag.Int("px", 768, "output image size in pixels")
	out := flag.String("out", "out", "output directory")
	move := flag.Bool("move-road", true, "demo: move the road and recompute only affected chunks")
	flag.Parse()

	ter := terrain.New(*seed)
	params := scatter.DefaultParams()
	rd := buildRoad(*size, 0)
	sc := scatter.New(*seed, ter, rd, params)
	mp := render.NewMap(sc, *size, *px)

	insts := sc.Instances(*size)
	totalChunks := sc.Recomputed
	fmt.Printf("[full] seed=%d chunks=%d %s\n", *seed, totalChunks, render.Summary(insts))
	if w, r := validate(sc, insts); w > 0 || r > 0 {
		log.Fatalf("placement violation: onWater=%d onRoad=%d", w, r)
	}
	fmt.Println("[full] no instance on water or road: OK")

	p1, err := mp.Distribution(insts, *out, "distribution.png")
	if err != nil {
		log.Fatal(err)
	}
	p2, err := mp.Instances(insts, *out, "instances.png")
	if err != nil {
		log.Fatal(err)
	}
	p3, bad, err := mp.RootErrors(insts, *out, "root_errors.png")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[render] %s\n[render] %s\n[render] %s (floating-root errors: %d)\n", p1, p2, p3, bad)

	if !*move {
		return
	}

	// snapshot instances per chunk to verify determinism after the edit
	type key struct{ cx, cy int }
	before := make(map[key][]scatter.Instance)
	cs := params.ChunkSize
	chunkOf := func(x, y float64) key { return key{int(math.Floor(x / cs)), int(math.Floor(y / cs))} }
	for _, in := range insts {
		k := chunkOf(in.X, in.Y)
		before[k] = append(before[k], in)
	}

	newRoad := buildRoad(*size, *size*0.14)
	affected := rd.AffectedChunks(cs)
	for k := range newRoad.AffectedChunks(cs) {
		affected[k] = struct{}{}
	}
	invalidated := sc.MoveRoad(newRoad)
	insts2 := sc.Instances(*size)
	fmt.Printf("[move] invalidated=%d/%d chunks, recomputed=%d cacheHits=%d %s\n",
		invalidated, totalChunks, sc.Recomputed, sc.CacheHits, render.Summary(insts2))
	if w, r := validate(sc, insts2); w > 0 || r > 0 {
		log.Fatalf("placement violation after move: onWater=%d onRoad=%d", w, r)
	}

	// same seed => untouched chunks must be bit-identical
	mismatch := 0
	for _, in := range insts2 {
		k := chunkOf(in.X, in.Y)
		if _, touched := affected[[2]int{k.cx, k.cy}]; touched {
			continue
		}
		found := false
		for _, old := range before[k] {
			if old == in {
				found = true
				break
			}
		}
		if !found {
			mismatch++
		}
	}
	if mismatch > 0 {
		log.Fatalf("determinism broken: %d instances changed outside affected chunks", mismatch)
	}
	fmt.Println("[move] untouched chunks identical under same seed: OK")

	p4, err := mp.Distribution(insts2, *out, "distribution_moved.png")
	if err != nil {
		log.Fatal(err)
	}
	p5, bad2, err := mp.RootErrors(insts2, *out, "root_errors_moved.png")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[render] %s\n[render] %s (floating-root errors: %d)\n", p4, p5, bad2)
}
