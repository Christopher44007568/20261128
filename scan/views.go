package scan

import "assetpack/asset"

// badgeRank defines precedence when an asset has multiple problems:
// cycle > duplicate id > missing texture > missing reference.
func badgeRank(badge string) int {
	switch badge {
	case BadgeCycle:
		return 4
	case BadgeDuplicateID:
		return 3
	case BadgeMissingTex:
		return 2
	case BadgeMissingRef:
		return 1
	default:
		return 0
	}
}

func badgeFor(d Diagnostic) string {
	switch d.Code {
	case CodeCycle:
		return BadgeCycle
	case CodeDuplicateID:
		return BadgeDuplicateID
	case CodeMissingTex:
		return BadgeMissingTex
	case CodeMissingRef:
		return BadgeMissingRef
	default:
		return BadgeOK
	}
}

// buildNodeViews attaches the concrete problem source to every asset.
// Scene-level diagnostics also flag the scene asset so a broken scene is
// never silently rendered as healthy.
func buildNodeViews(assets []*asset.Asset, diags []Diagnostic) []NodeView {
	type mark struct {
		badge string
		diag  *Diagnostic
	}
	marks := map[string]*mark{}

	get := func(id string) *mark {
		m, ok := marks[id]
		if !ok {
			m = &mark{badge: BadgeOK}
			marks[id] = m
		}
		return m
	}

	for i := range diags {
		d := diags[i]
		badge := badgeFor(d)
		m := get(d.AssetID)
		if badgeRank(badge) > badgeRank(m.badge) {
			m.badge = badge
			cp := d
			m.diag = &cp
		}
	}

	views := make([]NodeView, 0, len(assets))
	for _, a := range assets {
		view := NodeView{ID: a.ID, Kind: a.Kind, Badge: BadgeOK}
		if m, ok := marks[a.ID]; ok {
			view.Badge = m.badge
			view.Diagnostic = m.diag
		}
		views = append(views, view)
	}
	return views
}
