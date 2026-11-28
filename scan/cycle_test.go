package scan_test

import (
	"testing"

	"assetpack/asset"
	"assetpack/scan"
)

func TestAssetLevelSelfCycle(t *testing.T) {
	// A mesh whose material points back through a chain into itself.
	in := &asset.Input{
		Name: "asset-cycle",
		Assets: []*asset.Asset{
			{ID: "tex", Kind: asset.KindTexture, Color: [3]uint8{1, 2, 3}},
			{ID: "mat", Kind: asset.KindMaterial, TextureID: "tex"},
			{ID: "m1", Kind: asset.KindMesh, MaterialID: "m2"},
			{ID: "m2", Kind: asset.KindMesh, MaterialID: "m1"},
		},
	}
	report := scan.Run(in)
	var found bool
	for _, d := range report.Diagnostics {
		if d.Code == scan.CodeCycle {
			found = true
			if len(d.Cycle) < 3 {
				t.Errorf("cycle path too short: %v", d.Cycle)
			}
		}
	}
	if !found {
		t.Fatalf("expected asset-level cycle, got %+v", report.Diagnostics)
	}
}

func TestSceneParentMissingIsReported(t *testing.T) {
	in := &asset.Input{
		Name: "dangling-parent",
		Assets: []*asset.Asset{
			{
				ID:   "scene",
				Kind: asset.KindScene,
				Nodes: []asset.Node{
					{Name: "child", ParentID: "ghost"},
				},
			},
		},
	}
	report := scan.Run(in)
	counts := codes(report)
	if counts[scan.CodeMissingRef] != 1 {
		t.Fatalf("expected 1 missing reference, got %+v", report.Diagnostics)
	}
	if counts[scan.CodeCycle] != 0 {
		t.Fatalf("did not expect a cycle, got %+v", report.Diagnostics)
	}
}
