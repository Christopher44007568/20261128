package scan_test

import (
	"testing"

	"assetpack/asset"
	"assetpack/fixtures"
	"assetpack/scan"
)

func codes(report *scan.Report) map[string]int {
	out := map[string]int{}
	for _, d := range report.Diagnostics {
		out[d.Code]++
	}
	return out
}

func TestCompletePackageIsClean(t *testing.T) {
	report := scan.Run(fixtures.Complete())
	if report.HasErrors {
		t.Fatalf("expected no errors, got %d: %+v", len(report.Diagnostics), report.Diagnostics)
	}
	for _, node := range report.Nodes {
		if node.Badge != scan.BadgeOK {
			t.Errorf("node %s badge = %s, want OK", node.ID, node.Badge)
		}
	}
}

func TestMissingTextureDetectedInPreview(t *testing.T) {
	report := scan.Run(fixtures.MissingTexture())
	if !report.HasErrors {
		t.Fatal("expected errors for missing-texture package")
	}
	counts := codes(report)
	if counts[scan.CodeMissingTex] < 2 {
		t.Fatalf("expected >=2 missing-texture diagnostics, got %+v", counts)
	}

	byID := map[string]scan.NodeView{}
	for _, node := range report.Nodes {
		byID[node.ID] = node
	}
	if byID["mat-metal"].Badge != scan.BadgeMissingTex {
		t.Errorf("mat-metal badge = %s, want MISSING_TEXTURE", byID["mat-metal"].Badge)
	}
	if byID["mat-plain"].Badge != scan.BadgeMissingTex {
		t.Errorf("mat-plain badge = %s, want MISSING_TEXTURE", byID["mat-plain"].Badge)
	}
	if byID["mat-brick"].Badge != scan.BadgeOK {
		t.Errorf("mat-brick should stay healthy, got %s", byID["mat-brick"].Badge)
	}
}

func TestCycleDetected(t *testing.T) {
	report := scan.Run(fixtures.Cycle())
	counts := codes(report)
	if counts[scan.CodeCycle] == 0 {
		t.Fatalf("expected a cycle diagnostic, got %+v", report.Diagnostics)
	}
	var found bool
	for _, d := range report.Diagnostics {
		if d.Code == scan.CodeCycle && d.AssetID == "scene-loop" && len(d.Cycle) >= 3 {
			found = true
		}
	}
	if !found {
		t.Fatalf("cycle diagnostic missing or malformed: %+v", report.Diagnostics)
	}

	for _, node := range report.Nodes {
		if node.ID == "scene-loop" && node.Badge != scan.BadgeCycle {
			t.Errorf("scene-loop badge = %s, want CYCLIC_DEPENDENCY", node.Badge)
		}
	}
}

func TestDuplicateIDDetected(t *testing.T) {
	report := scan.Run(fixtures.DuplicateID())
	counts := codes(report)
	if counts[scan.CodeDuplicateID] != 1 {
		t.Fatalf("expected 1 duplicate-id diagnostic, got %+v", counts)
	}
	for _, node := range report.Nodes {
		if node.ID == "tex-dup" && node.Badge != scan.BadgeDuplicateID {
			t.Errorf("tex-dup badge = %s, want DUPLICATE_ID", node.Badge)
		}
	}
}

func TestMissingReferenceToMesh(t *testing.T) {
	in := &asset.Input{
		Name: "dangling",
		Assets: []*asset.Asset{
			{
				ID: "scene-x", Kind: asset.KindScene,
				Nodes: []asset.Node{{Name: "n", MeshID: "ghost"}},
			},
		},
	}
	report := scan.Run(in)
	counts := codes(report)
	if counts[scan.CodeMissingRef] != 1 {
		t.Fatalf("expected 1 missing-reference diagnostic, got %+v", report.Diagnostics)
	}
	if report.Nodes[0].Badge != scan.BadgeMissingRef {
		t.Errorf("badge = %s, want MISSING_REFERENCE", report.Nodes[0].Badge)
	}
}
