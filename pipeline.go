package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// PipelineResults keeps every produced frame and all statistics.
type PipelineResults struct {
	Before      *image.RGBA
	After       *image.RGBA
	Diff        *image.RGBA
	BatchBlocks *image.RGBA
	Unsafe      *image.RGBA
	UnsafeDiff  *image.RGBA

	BeforeStats FrameStats
	AfterStats  FrameStats
	UnsafeStats FrameStats

	Quality       Quality
	UnsafeQuality Quality
	Policy        QualityPolicy
	Accepted      bool
	Reasons       []string

	Batches   []Batch
	Culling   CullReport
	Scene     SceneInfo
	Materials []Material
	Kept      []Instance
}

// RunPipeline executes culling, both merge strategies and all renderers.
func RunPipeline(outputDir string) (PipelineResults, error) {
	meshes, materials, allInstances := BuildDemo()
	cam := DemoCamera()
	meshByName := map[string]Mesh{}
	for _, mesh := range meshes {
		meshByName[mesh.Name] = mesh
	}

	kept, culled := CompressInstances(allInstances, cam)
	strictKept, strictCulled := StrictExclusiveCull(allInstances, cam)

	edgeIDs := make([]int, 0)
	for _, inst := range kept {
		b := inst.WorldBounds()
		f := cam.FrustumBounds()
		touching := approxEqual(b.Min.X, f.Min.X, 1e-9) ||
			approxEqual(b.Max.X, f.Max.X, 1e-9) ||
			approxEqual(b.Min.Y, f.Min.Y, 1e-9) ||
			approxEqual(b.Max.Y, f.Max.Y, 1e-9) ||
			approxEqual(b.Min.Z, f.Min.Z, 1e-9) ||
			approxEqual(b.Max.Z, f.Max.Z, 1e-9)
		if touching {
			edgeIDs = append(edgeIDs, inst.ID)
		}
	}
	cullReport := CullReport{
		InputCount:        len(allInstances),
		KeptCount:         len(kept),
		CulledCount:       len(culled),
		StrictCullKept:    len(strictKept),
		StrictCullDropped: len(strictCulled),
		EdgeObjectsKept:   edgeIDs,
	}
	for _, inst := range culled {
		cullReport.CulledIDs = append(cullReport.CulledIDs, inst.ID)
	}

	naive := NaiveBatches(kept)
	safe := SafeMergeBatches(kept)
	unsafe := UnsafeGlobalBatches(kept)

	beforeImg, beforeStats := NewRenderer(cam, meshes, materials).Render(naive, RenderConfig{DepthTest: true})
	afterImg, afterStats := NewRenderer(cam, meshes, materials).Render(safe, RenderConfig{DepthTest: true})
	// The unsafe control groups by material globally and drops ordered depth
	// submission; rasterizing without the z-test exposes the visual regression.
	unsafeImg, unsafeStats := NewRenderer(cam, meshes, materials).Render(unsafe, RenderConfig{DepthTest: false})
	blockImg, _ := NewRenderer(cam, meshes, materials).Render(safe, RenderConfig{DepthTest: true, UseBatchColors: true})

	quality := CompareImages(beforeImg, afterImg)
	unsafeQuality := CompareImages(beforeImg, unsafeImg)
	policy := QualityPolicy{
		MaxChangedPixels:          0,
		MaxMeanAbsError:           0,
		RequireCoveragePreserved:  true,
		RequireTrianglesPreserved: true,
	}
	accepted, reasons := Evaluate(quality, beforeStats, afterStats, policy)

	diffImg := DiffImage(beforeImg, afterImg, 4)
	unsafeDiffImg := DiffImage(beforeImg, unsafeImg, 4)

	sceneInfo := SceneInfo{
		Width: cam.Width, Height: cam.Height,
		Instances: len(allInstances), Materials: len(materials),
		Triangles: afterStats.TrianglesSubmitted,
	}

	results := PipelineResults{
		Before: beforeImg, After: afterImg, Diff: diffImg, BatchBlocks: blockImg,
		Unsafe: unsafeImg, UnsafeDiff: unsafeDiffImg,
		BeforeStats: beforeStats, AfterStats: afterStats, UnsafeStats: unsafeStats,
		Quality: quality, UnsafeQuality: unsafeQuality, Policy: policy,
		Accepted: accepted, Reasons: reasons, Batches: safe, Culling: cullReport,
		Scene: sceneInfo, Materials: materials, Kept: kept,
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return results, err
	}
	frames := map[string]*image.RGBA{
		"before.png": beforeImg, "after.png": afterImg, "diff.png": diffImg,
		"batch_blocks.png": blockImg, "unsafe_after.png": unsafeImg,
		"unsafe_diff.png": unsafeDiffImg,
	}
	for name, img := range frames {
		if err := writePNG(filepath.Join(outputDir, name), img); err != nil {
			return results, err
		}
	}
	return results, nil
}

func writePNG(path string, img *image.RGBA) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
