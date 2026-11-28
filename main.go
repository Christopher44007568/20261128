package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type renderReport struct {
	Scene          string       `json:"scene"`
	Depth          int          `json:"depth"`
	GridResolution int          `json:"gridResolution"`
	LiveNodes      int          `json:"liveNodes"`
	BranchNodes    int          `json:"branchNodes"`
	LeafNodes      int          `json:"leafNodes"`
	Width          int          `json:"width"`
	Height         int          `json:"height"`
	CameraPosition Vec3         `json:"cameraPosition"`
	CutPlane       planeReport  `json:"cutPlane"`
	Images         []string     `json:"images"`
	Solid          *RenderStats `json:"solid,omitempty"`
	Cutaway        *RenderStats `json:"cutaway,omitempty"`
	Heatmap        *RenderStats `json:"heatmap,omitempty"`
}

type planeReport struct {
	Normal Vec3    `json:"normal"`
	Offset float64 `json:"offset"`
}

func main() {
	outputDir := flag.String("out", "artifacts", "directory for PPM images and render-stats.json")
	width := flag.Int("width", 640, "render width in pixels")
	height := flag.Int("height", 480, "render height in pixels")
	depth := flag.Int("depth", 7, "octree depth, from 1 to 10")
	mode := flag.String("mode", "all", "render mode: all, solid, cutaway, or heatmap")
	flag.Parse()

	if *width < 8 || *width > 4096 || *height < 8 || *height > 4096 {
		fatalf("width and height must be between 8 and 4096")
	}
	if *depth < 1 || *depth > 10 {
		fatalf("depth must be between 1 and 10")
	}
	modeName := strings.ToLower(*mode)
	if modeName != "all" && modeName != string(ModeSolid) && modeName != string(ModeCutaway) && modeName != string(ModeHeatmap) {
		fatalf("mode must be all, solid, cutaway, or heatmap")
	}

	start := time.Now()
	tree := BuildDemoScene(*depth)
	camera := DefaultCamera()
	clip := CutPlaneForScene()
	nodes, branches, leaves := tree.LiveStats()
	report := renderReport{
		Scene:          "atrium",
		Depth:          tree.Depth,
		GridResolution: tree.Resolution,
		LiveNodes:      nodes,
		BranchNodes:    branches,
		LeafNodes:      leaves,
		Width:          *width,
		Height:         *height,
		CameraPosition: camera.Position,
		CutPlane: planeReport{
			Normal: clip.Normal,
			Offset: clip.Offset,
		},
	}

	modes := []RenderMode{ModeSolid, ModeCutaway, ModeHeatmap}
	for _, current := range modes {
		if modeName != "all" && modeName != string(current) {
			continue
		}
		renderStart := time.Now()
		result := RenderImage(tree, camera, *width, *height, current)
		name := string(current) + ".ppm"
		imagePath := filepath.Join(*outputDir, name)
		if err := result.Image.WritePPM(imagePath); err != nil {
			fatalf("write %s: %v", imagePath, err)
		}
		report.Images = append(report.Images, name)
		switch current {
		case ModeSolid:
			report.Solid = &result.Stats
		case ModeCutaway:
			report.Cutaway = &result.Stats
		case ModeHeatmap:
			report.Heatmap = &result.Stats
		}
		fmt.Printf("%s: %s (%d hits, %.1f nodes/ray, %s)\n",
			current, imagePath, result.Stats.Hits, result.Stats.MeanRayCost,
			time.Since(renderStart).Round(time.Millisecond))
	}

	reportPath := filepath.Join(*outputDir, "render-stats.json")
	if err := writeReport(reportPath, report); err != nil {
		fatalf("write %s: %v", reportPath, err)
	}
	fmt.Printf("stats: %s\n", reportPath)
	fmt.Printf("tree: %d live nodes (%d branches, %d leaves), total %s\n",
		nodes, branches, leaves, time.Since(start).Round(time.Millisecond))
}

func writeReport(path string, report renderReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
