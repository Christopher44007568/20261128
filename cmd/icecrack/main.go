package main

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"

	icecrack "icecrack"
)

type stats struct {
	Seed            uint64  `json:"seed"`
	GridN           int     `json:"grid_n"`
	LakeCells       int     `json:"lake_cells"`
	CrackCells      int     `json:"crack_cells"`
	TipsSpawned     int     `json:"tips_spawned"`
	Branches        int     `json:"branches"`
	Junctions       int     `json:"junctions"`
	ThroughCells    int     `json:"through_thickness_cells"`
	CollidableCells int     `json:"collidable_cells"`
	CollidableOK    bool    `json:"collidable_connected"`
	MaxCrackDepth   float64 `json:"max_crack_depth"`
	MeanCrackDepth  float64 `json:"mean_crack_depth"`
	Validated       bool    `json:"validated"`
}

func buildStats(w *icecrack.World, coll *icecrack.Collidable) stats {
	s := stats{
		Seed:            w.Seed,
		GridN:           w.N,
		LakeCells:       w.Lake.InsideCt,
		CrackCells:      w.CrackCells,
		TipsSpawned:     w.TipCount,
		Branches:        w.BranchCount,
		Junctions:       w.JunctionCount,
		CollidableCells: coll.Count,
		CollidableOK:    coll.Connected,
		Validated:       w.Validate() == nil,
	}
	depthSum := 0.0
	for k := 0; k < w.N*w.N; k++ {
		if w.Crack[k] {
			depthSum += w.Depth[k]
			if w.Depth[k] >= 1 {
				s.ThroughCells++
			}
			if w.Depth[k] > s.MaxCrackDepth {
				s.MaxCrackDepth = w.Depth[k]
			}
		}
	}
	if s.CrackCells > 0 {
		s.MeanCrackDepth = depthSum / float64(s.CrackCells)
	}
	return s
}

func main() {
	outDir := "artifacts"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	const n = 240
	world := icecrack.NewWorld(n, 42)
	if err := world.Validate(); err != nil {
		panic(err)
	}
	coll := world.CollidableSurface()
	ren := icecrack.NewRenderer(world)

	savePNG(filepath.Join(outDir, "ice_surface.png"), ren.RenderSurface())
	savePNG(filepath.Join(outDir, "crack_depth.png"), ren.RenderDepthMap())
	savePNG(filepath.Join(outDir, "local_fracture.png"), ren.RenderFracture(48))
	savePNG(filepath.Join(outDir, "collision_surface.png"), ren.RenderCollision(coll))
	writeJSON(filepath.Join(outDir, "stats.json"), buildStats(world, coll))

	// Regeneration must produce a fresh but still valid and collidable surface.
	regen := icecrack.Regenerate(n, 7)
	if err := regen.Validate(); err != nil {
		panic(err)
	}
	regenColl := regen.CollidableSurface()
	regenRen := icecrack.NewRenderer(regen)
	savePNG(filepath.Join(outDir, "ice_surface_regen.png"), regenRen.RenderSurface())
	savePNG(filepath.Join(outDir, "crack_depth_regen.png"), regenRen.RenderDepthMap())
	writeJSON(filepath.Join(outDir, "stats_regen.json"), buildStats(regen, regenColl))
}

func savePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := icecrack.WritePNG(f, img); err != nil {
		panic(err)
	}
}

func writeJSON(path string, v any) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
}
