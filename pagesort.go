package main

import "sort"

// sortedPageIDs returns deterministic ordering for stable diagrams.
func sortedPageIDs(m map[PageID]PageState) []PageID {
	ids := make([]PageID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		x, y := ids[a], ids[b]
		if x.Level != y.Level {
			return x.Level < y.Level
		}
		if x.TY != y.TY {
			return x.TY < y.TY
		}
		return x.TX < y.TX
	})
	return ids
}

// orderedRequests returns request ids coarsest-level first so streaming
// establishes the conservative fallback pages before filling fine rings.
func orderedRequests(want map[PageID]bool) []PageID {
	ids := make([]PageID, 0, len(want))
	for id := range want {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		x, y := ids[a], ids[b]
		if x.Level != y.Level {
			return x.Level > y.Level
		}
		if x.TY != y.TY {
			return x.TY < y.TY
		}
		return x.TX < y.TX
	})
	return ids
}

// allPageIDs lists every clipmap page id at every level (for timelines).
func allPageIDs(gen int) []PageID {
	var ids []PageID
	for l := 0; l < levels; l++ {
		n := tileCount(l)
		for ty := 0; ty < n; ty++ {
			for tx := 0; tx < n; tx++ {
				ids = append(ids, PageID{Gen: gen, Level: l, TX: tx, TY: ty})
			}
		}
	}
	return ids
}
