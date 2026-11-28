package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"terrainflow/terrain"
)

type report struct {
	Seed               uint64  `json:"seed"`
	Width              int     `json:"width"`
	Height             int     `json:"height"`
	IterationBudget    int     `json:"iteration_budget"`
	CompletedSteps     int     `json:"completed_steps"`
	RiverThreshold     float64 `json:"river_threshold"`
	RiverCells         int     `json:"river_cells"`
	ChangedCells       int     `json:"changed_cells"`
	MaxDrop            float64 `json:"max_drop"`
	ErodedCells        int     `json:"eroded_cells"`
	DepositedCells     int     `json:"deposited_cells"`
	MaxErosion         float64 `json:"max_erosion"`
	MaxDeposition      float64 `json:"max_deposition"`
	RoutesReachOutlet  bool    `json:"routes_reach_outlet"`
	IncrementalMatches bool    `json:"incremental_matches_one_shot"`
	MaxIncrementalDiff float64 `json:"max_incremental_diff"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "terrain:", err)
		os.Exit(1)
	}
}

func run() error {
	width := flag.Int("width", 660, "terrain width in cells")
	height := flag.Int("height", 540, "terrain height in cells")
	seed := flag.Uint64("seed", 42, "deterministic terrain seed")
	iterations := flag.Int("iterations", 36, "fixed erosion iteration budget")
	outDir := flag.String("out", "artifacts", "PNG output directory")
	flag.Parse()

	cfg := terrain.DefaultConfig(*seed)
	cfg.Width, cfg.Height, cfg.Iterations = *width, *height, *iterations
	t, err := terrain.New(cfg)
	if err != nil {
		return err
	}
	if err := t.AllPathsReachOutlet(); err != nil {
		return fmt.Errorf("hydrology validation: %w", err)
	}

	prefix := fmt.Sprintf("seed%d", *seed)
	initialPath := filepath.Join(*outDir, prefix+"_initial.png")
	erodedPath := filepath.Join(*outDir, prefix+"_eroded.png")
	heatmapPath := filepath.Join(*outDir, prefix+"_drop_heatmap.png")
	if err := t.RenderInitial(initialPath); err != nil {
		return err
	}

	t.ErodeFixed(cfg.Iterations)
	if err := t.RenderEroded(erodedPath); err != nil {
		return err
	}
	if err := t.RenderDropHeatmap(heatmapPath); err != nil {
		return err
	}

	incremental, err := terrain.New(cfg)
	if err != nil {
		return err
	}
	for i := 0; i < cfg.Iterations; i++ {
		incremental.Step()
	}
	maxDiff := maxHeightDiff(t.Heights, incremental.Heights)
	matches := maxDiff <= 1e-12
	if !matches {
		return fmt.Errorf("incremental erosion diverged from one-shot run by %g", maxDiff)
	}
	incrementalEroded := filepath.Join(*outDir, "incremental_eroded.png")
	incrementalHeatmap := filepath.Join(*outDir, "incremental_drop_heatmap.png")
	if err := incremental.RenderEroded(incrementalEroded); err != nil {
		return err
	}
	if err := incremental.RenderDropHeatmap(incrementalHeatmap); err != nil {
		return err
	}

	r := report{
		Seed:               cfg.Seed,
		Width:              cfg.Width,
		Height:             cfg.Height,
		IterationBudget:    cfg.Iterations,
		CompletedSteps:     t.CompletedIterations,
		RiverThreshold:     t.RiverThreshold,
		RiverCells:         t.RiverCellCount(),
		ChangedCells:       t.ChangedCells,
		MaxDrop:            t.MaxDrop(),
		RoutesReachOutlet:  true,
		IncrementalMatches: matches,
		MaxIncrementalDiff: maxDiff,
	}
	changes := t.SummarizeChanges()
	r.ErodedCells = changes.ErodedCells
	r.DepositedCells = changes.DepositedCells
	r.MaxErosion = changes.MaxErosion
	r.MaxDeposition = changes.MaxDeposition
	if err := writeReport(filepath.Join(*outDir, "report.json"), r); err != nil {
		return err
	}
	fmt.Printf("seed=%d grid=%dx%d budget=%d river_cells=%d changed=%d max_drop=%.6f\n",
		r.Seed, r.Width, r.Height, r.IterationBudget, r.RiverCells, r.ChangedCells, r.MaxDrop)
	fmt.Printf("wrote %s, %s, %s and incremental verification images\n",
		initialPath, erodedPath, heatmapPath)
	return nil
}

func maxHeightDiff(a, b []float64) float64 {
	if len(a) != len(b) {
		return math.Inf(1)
	}
	maxDiff := 0.0
	for i := range a {
		diff := math.Abs(a[i] - b[i])
		if diff > maxDiff {
			maxDiff = diff
		}
	}
	return maxDiff
}

func writeReport(path string, r report) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
