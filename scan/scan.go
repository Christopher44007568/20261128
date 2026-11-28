package scan

import (
	"fmt"
	"sort"

	"assetpack/asset"
)

// Diagnostic codes surfaced in the preview stage.
const (
	CodeDuplicateID = "DUPLICATE_ID"
	CodeMissingRef  = "MISSING_REFERENCE"
	CodeMissingTex  = "MISSING_TEXTURE"
	CodeCycle       = "CYCLIC_DEPENDENCY"
)

// Severity levels.
const (
	SeverityError = "error"
)

// Diagnostic is one concrete problem located on an asset or scene node.
type Diagnostic struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	AssetID  string   `json:"assetId"`
	NodePath string   `json:"nodePath,omitempty"`
	RefID    string   `json:"refId,omitempty"`
	Message  string   `json:"message"`
	Cycle    []string `json:"cycle,omitempty"`
}

// Badges identify the concrete problem source of a preview node. They are
// mutually exclusive on a node; the most severe badge wins.
const (
	BadgeOK          = "OK"
	BadgeDuplicateID = "DUPLICATE_ID"
	BadgeMissingTex  = "MISSING_TEXTURE"
	BadgeMissingRef  = "MISSING_REFERENCE"
	BadgeCycle       = "CYCLIC_DEPENDENCY"
)

// NodeView is the preview-stage view for a single asset.
type NodeView struct {
	ID         string      `json:"id"`
	Kind       asset.Kind  `json:"kind"`
	Badge      string      `json:"badge"`
	Diagnostic *Diagnostic `json:"diagnostic,omitempty"`
}

// Report is the full result of scanning an input package.
type Report struct {
	PackageName string       `json:"packageName"`
	HasErrors   bool         `json:"hasErrors"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	Nodes       []NodeView   `json:"nodes"`
}

// Run performs dependency scanning over an input package.
//
// It detects, in preview stage:
//   - duplicate asset IDs,
//   - missing referenced assets (including missing textures on materials),
//   - cyclic dependencies across material/mesh/scene references and
//     scene node parent links.
func Run(in *asset.Input) *Report {
	r := &Report{PackageName: in.Name}

	firstIndex := map[string]int{}
	duplicates := map[string]bool{}
	for i, a := range in.Assets {
		if _, ok := firstIndex[a.ID]; !ok {
			firstIndex[a.ID] = i
		} else {
			duplicates[a.ID] = true
		}
	}

	// Deterministic diagnostic order.
	dupIDs := make([]string, 0, len(duplicates))
	for id := range duplicates {
		dupIDs = append(dupIDs, id)
	}
	sort.Strings(dupIDs)
	for _, id := range dupIDs {
		r.add(Diagnostic{
			Code:     CodeDuplicateID,
			Severity: SeverityError,
			AssetID:  id,
			Message: fmt.Sprintf("duplicate asset id %q: %d assets share the same id",
				id, countID(in.Assets, id)),
		})
	}

	// Existing ids: assets with duplicate ids still exist as references.
	exists := map[string]bool{}
	for _, a := range in.Assets {
		exists[a.ID] = true
	}

	// Missing references, including missing textures.
	for _, a := range in.Assets {
		switch a.Kind {
		case asset.KindMaterial:
			if a.TextureID == "" {
				r.add(missingDiagnostic(a.ID, "", "", asset.KindTexture))
			} else if !exists[a.TextureID] {
				r.add(missingDiagnostic(a.ID, "", a.TextureID, asset.KindTexture))
			}
		case asset.KindMesh:
			if a.MaterialID != "" && !exists[a.MaterialID] {
				r.add(missingDiagnostic(a.ID, "", a.MaterialID, asset.KindMaterial))
			}
		case asset.KindScene:
			nodeNames := map[string]bool{}
			for _, node := range a.Nodes {
				nodeNames[node.Name] = true
			}
			for _, node := range a.Nodes {
				if node.MeshID != "" && !exists[node.MeshID] {
					r.add(missingDiagnostic(a.ID, node.Name, node.MeshID, asset.KindMesh))
				}
				if node.ParentID != "" && !nodeNames[node.ParentID] {
					r.add(missingDiagnostic(a.ID, node.Name, node.ParentID, asset.KindScene))
				}
			}
			for _, cyc := range detectSceneCycles(a) {
				r.add(Diagnostic{
					Code:     CodeCycle,
					Severity: SeverityError,
					AssetID:  a.ID,
					Message:  fmt.Sprintf("scene %q parent cycle: %v", a.ID, cyc),
					Cycle:    cyc,
				})
			}
		}
	}

	// Cyclic dependencies over the full reference graph.
	for _, cyc := range detectCycles(in.Assets) {
		r.add(Diagnostic{
			Code:     CodeCycle,
			Severity: SeverityError,
			AssetID:  cyc[0],
			Message:  fmt.Sprintf("cyclic dependency: %v", cyc),
			Cycle:    cyc,
		})
	}

	r.Nodes = buildNodeViews(in.Assets, r.Diagnostics)
	r.HasErrors = len(r.Diagnostics) > 0
	return r
}

func (r *Report) add(d Diagnostic) {
	r.Diagnostics = append(r.Diagnostics, d)
}

func countID(assets []*asset.Asset, id string) int {
	n := 0
	for _, a := range assets {
		if a.ID == id {
			n++
		}
	}
	return n
}

func missingDiagnostic(assetID, nodePath, refID string, want asset.Kind) Diagnostic {
	d := Diagnostic{
		Code:     CodeMissingRef,
		Severity: SeverityError,
		AssetID:  assetID,
		NodePath: nodePath,
		RefID:    refID,
	}
	if want == asset.KindTexture {
		d.Code = CodeMissingTex
		if refID == "" {
			d.Message = fmt.Sprintf("material %q references no texture", assetID)
		} else {
			d.Message = fmt.Sprintf("material %q references missing texture %q", assetID, refID)
		}
		return d
	}
	if refID == "" {
		d.Message = fmt.Sprintf("asset %q has a missing %s reference", assetID, want)
	} else {
		d.Message = fmt.Sprintf("asset %q references missing %s %q", assetID, want, refID)
	}
	return d
}
