package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestSafeMergeKeepsMaterialsOrderAndRuns(t *testing.T) {
	instances := []Instance{
		{ID: 0, Material: 1}, {ID: 1, Material: 1},
		{ID: 2, Material: 0},
		{ID: 3, Material: 1}, {ID: 4, Material: 1},
	}
	batches := SafeMergeBatches(instances)
	if len(batches) != 3 {
		t.Fatalf("expected 3 same-material runs, got %d", len(batches))
	}

	flatID := 0
	for _, batch := range batches {
		for _, inst := range batch.Instances {
			if inst.ID != flatID {
				t.Fatalf("submission order changed at position %d: got ID %d", flatID, inst.ID)
			}
			if inst.Material != batch.Material {
				t.Fatalf("batch material %d contains instance material %d", batch.Material, inst.Material)
			}
			flatID++
		}
	}

	naive := NaiveBatches(instances)
	if len(naive) != len(instances) {
		t.Fatalf("naive path must keep one batch per instance")
	}

	unsafe := UnsafeGlobalBatches(instances)
	if len(unsafe) != 2 {
		t.Fatalf("global grouping expected 2 material groups, got %d", len(unsafe))
	}
}

func TestInclusiveCullingKeepsEdgeTouchingObjects(t *testing.T) {
	cam := DemoCamera()
	instances := []Instance{
		// Touches the left frustum plane exactly.
		{ID: 10, Center: Vec3{X: -440, Y: 0, Z: 50}, Half: Vec3{X: 40, Y: 20, Z: 1}},
		// Touches the near and far planes exactly.
		{ID: 11, Center: Vec3{X: 0, Y: 0, Z: 100}, Half: Vec3{X: 20, Y: 20, Z: 100}},
		// Strictly outside the right plane.
		{ID: 12, Center: Vec3{X: 560, Y: 0, Z: 50}, Half: Vec3{X: 20, Y: 20, Z: 1}},
	}

	kept, culled := CompressInstances(instances, cam)
	if len(kept) != 2 || len(culled) != 1 {
		t.Fatalf("inclusive cull = kept %d culled %d, want 2/1", len(kept), len(culled))
	}
	if kept[0].ID != 10 || kept[1].ID != 11 {
		t.Fatalf("edge objects missing or reordered: %+v", kept)
	}
	if culled[0].ID != 12 {
		t.Fatalf("only the strictly outside instance may be culled, got %d", culled[0].ID)
	}

	strictKept, _ := StrictExclusiveCull(instances, cam)
	if len(strictKept) != 0 {
		t.Fatalf("strict exclusive culling must demonstrate boundary loss, kept %d", len(strictKept))
	}
}

func TestDepthOrderingSurvivesSafeMerging(t *testing.T) {
	meshes := []Mesh{quadMesh()}
	materials := []Material{{Name: "a", Color: [3]uint8{255, 0, 0}}}
	cam := Camera{
		Width: 4, Height: 4, Left: -2, Right: 2, Bottom: -2, Top: 2,
		Near: 0, Far: 100, Background: [3]uint8{0, 0, 0},
	}
	// Same material and overlapping screen area; nearer instance is submitted last.
	instances := []Instance{
		{ID: 0, Mesh: "quad", Material: 0, Center: Vec3{Z: 80}, Half: Vec3{X: 1, Y: 1, Z: 1}},
		{ID: 1, Mesh: "quad", Material: 0, Center: Vec3{Z: 20}, Half: Vec3{X: 1, Y: 1, Z: 1}},
	}

	naiveImg, _ := NewRenderer(cam, meshes, materials).Render(NaiveBatches(instances), RenderConfig{DepthTest: true})
	mergedImg, stats := NewRenderer(cam, meshes, materials).Render(SafeMergeBatches(instances), RenderConfig{DepthTest: true})

	if stats.DrawCalls != 1 || stats.CoveredPixels != 4 || stats.ShadedPixels != 8 {
		t.Fatalf("unexpected merged stats: %+v", stats)
	}
	if !imagesEqual(naiveImg, mergedImg) {
		t.Fatalf("same-material depth ordering changed after safe merging")
	}

	// Interleaved materials: global grouping moves the far red instance after
	// the near blue instance, which a no-depth rasterizer cannot repair.
	twoMaterials := []Material{
		{Name: "a", Color: [3]uint8{255, 0, 0}},
		{Name: "b", Color: [3]uint8{0, 0, 255}},
	}
	interleaved := []Instance{
		{ID: 0, Mesh: "quad", Material: 0, Center: Vec3{Z: 20}, Half: Vec3{X: 1, Y: 1, Z: 1}},
		{ID: 1, Mesh: "quad", Material: 1, Center: Vec3{Z: 80}, Half: Vec3{X: 1, Y: 1, Z: 1}},
		{ID: 2, Mesh: "quad", Material: 0, Center: Vec3{Z: 90}, Half: Vec3{X: 1, Y: 1, Z: 1}},
	}
	reference, _ := NewRenderer(cam, meshes, twoMaterials).Render(NaiveBatches(interleaved), RenderConfig{DepthTest: true})
	regressed, _ := NewRenderer(cam, meshes, twoMaterials).Render(UnsafeGlobalBatches(interleaved), RenderConfig{DepthTest: false})
	if imagesEqual(reference, regressed) {
		t.Fatalf("global material regrouping must reorder interleaved occlusion")
	}
}

func TestEndToEndPipelineAndQualityGate(t *testing.T) {
	dir := t.TempDir()
	results, err := RunPipeline(dir)
	if err != nil {
		t.Fatalf("pipeline: %v", err)
	}
	if !results.Accepted || len(results.Reasons) != 0 {
		t.Fatalf("safe optimization rejected: %v", results.Reasons)
	}
	if results.Quality.ChangedPixels != 0 || results.Quality.MeanAbsError != 0 {
		t.Fatalf("safe path must be pixel-identical, got %+v", results.Quality)
	}
	if results.UnsafeQuality.ChangedPixels == 0 {
		t.Fatalf("unsafe control path must show measurable visual damage")
	}
	if results.BeforeStats.TrianglesSubmitted != results.AfterStats.TrianglesSubmitted ||
		results.BeforeStats.TrianglesRasterized != results.AfterStats.TrianglesRasterized ||
		results.BeforeStats.CoveredPixels != results.AfterStats.CoveredPixels {
		t.Fatalf("triangle or coverage statistics diverged")
	}
	if results.AfterStats.DrawCalls >= results.BeforeStats.DrawCalls {
		t.Fatalf("expected fewer draw calls after safe merge")
	}

	for _, id := range results.Culling.EdgeObjectsKept {
		found := false
		for _, inst := range results.Kept {
			if inst.ID == id {
				found = true
			}
		}
		if !found {
			t.Fatalf("edge object %d missing from compressed instance list", id)
		}
	}
	for _, name := range []string{"before.png", "after.png", "diff.png", "batch_blocks.png", "unsafe_after.png", "unsafe_diff.png"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("expected output %s: %v", name, err)
		}
	}
}

func imagesEqual(a, b *image.RGBA) bool {
	return string(a.Pix) == string(b.Pix)
}
