package main

// ---------------------------------------------------------------------------
// Naive manager: pages are released the moment they leave the viewport.
// Revisiting a region therefore means a full re-upload, and until the page
// lands the renderer must fall back, producing page-number and tree flicker.
// ---------------------------------------------------------------------------

type NaiveManager struct {
	world    *World
	resident map[PageID]*Page
	loading  map[PageID]bool
	current  map[PageID]bool
	ctr      *Counters
}

func NewNaive(w *World) *NaiveManager {
	return &NaiveManager{
		world:    w,
		resident: map[PageID]*Page{},
		loading:  map[PageID]bool{},
		current:  map[PageID]bool{},
		ctr:      newCounters(),
	}
}

func (m *NaiveManager) InvalidateStale(gen int) {
	for id := range m.resident {
		if id.Gen != gen {
			m.ctr.ContentEvictions++
			delete(m.resident, id)
		}
	}
	for id := range m.loading {
		if id.Gen != gen {
			m.ctr.StaleReuseBlocked++
			delete(m.loading, id)
		}
	}
}

func (m *NaiveManager) Update(cam Camera, frame int) {
	m.InvalidateStale(m.world.Light.Gen)
	want := requestSet(cam, m.world.Light.Gen, 0)

	// Immediate release of every page outside this frame's tight viewport.
	for id := range m.resident {
		if !want[id] {
			delete(m.resident, id)
			m.ctr.ImmediateReleases++
			m.ctr.ContentEvictions++
		}
	}
	for id := range m.loading {
		if !want[id] {
			delete(m.loading, id)
		}
	}

	// Promote finished uploads.
	for id := range m.loading {
		m.resident[id] = bakePage(id, m.world, frame)
		m.ctr.Uploads++
		delete(m.loading, id)
	}

	// Queue new requests up to the per-frame budget.
	budget := uploadBudget
	// Coarsest first: outer fallback pages must be resident before fine pages
	// so the low model is almost never reached.
	for _, id := range orderedRequests(want) {
		if budget == 0 {
			break
		}
		if m.resident[id] != nil || m.loading[id] {
			continue
		}
		m.loading[id] = true
		budget--
	}
	m.current = want
}

func (m *NaiveManager) ReadyPage(id PageID) *Page {
	if id.Gen != m.world.Light.Gen {
		m.ctr.StaleReuseBlocked++
		return nil
	}
	return m.resident[id]
}

func (m *NaiveManager) Counters() *Counters { return m.ctr }

func (m *NaiveManager) ResidentCount() int { return len(m.resident) }

func (m *NaiveManager) LoadingCount() int { return len(m.loading) }

func (m *NaiveManager) Snapshot() map[PageID]PageState {
	snap := map[PageID]PageState{}
	for id := range m.resident {
		snap[id] = PageReady
	}
	for id := range m.loading {
		snap[id] = PageLoading
	}
	return snap
}

// Resolve walks the conservative fallback chain: exact ring page, then any
// coarser ready page that geometrically contains the sample, then the low
// model. Coarse pages are coverage supersets, so silhouettes never invert.
func (m *NaiveManager) Resolve(cam Camera, x, y, frame float64) (float64, int, SampleState) {
	return resolveChain(m, m.world, cam, x, y, frame)
}

// ---------------------------------------------------------------------------
// Cached manager: bounded physical slot pool (LRU) plus a larger content
// cache, conservative residency margins, and the same coarse fallback chain.
// Pages leaving the viewport stay resident instead of being destroyed.
// ---------------------------------------------------------------------------

const (
	contentCacheCap = 768
	marginTiles     = 2
)

type CachedManager struct {
	world      *World
	slots      map[PageID]*Page // resident physical pages (poolSlots cap)
	lru        []PageID         // front = least recently used
	loading    map[PageID]bool
	content    map[PageID][]float64
	contentLRU []PageID
	current    map[PageID]bool
	marginSet  map[PageID]bool
	ctr        *Counters
}

func NewCached(w *World) *CachedManager {
	return &CachedManager{
		world:   w,
		slots:   map[PageID]*Page{},
		loading: map[PageID]bool{},
		content: map[PageID][]float64{},
		ctr:     newCounters(),
	}
}

func (m *CachedManager) InvalidateStale(gen int) {
	for id := range m.slots {
		if id.Gen != gen {
			m.ctr.ContentEvictions++
			m.storeContent(id, m.slots[id].Grid)
			delete(m.slots, id)
			m.removeSlotLRU(id)
		}
	}
	for id := range m.content {
		if id.Gen != gen {
			m.ctr.StaleReuseBlocked++
			delete(m.content, id)
			m.removeContentLRU(id)
		}
	}
	for id := range m.loading {
		if id.Gen != gen {
			m.ctr.StaleReuseBlocked++
			delete(m.loading, id)
		}
	}
}

func (m *CachedManager) touchSlotLRU(id PageID) {
	m.removeSlotLRU(id)
	m.lru = append(m.lru, id)
}

func (m *CachedManager) removeSlotLRU(id PageID) {
	for i, v := range m.lru {
		if v == id {
			m.lru = append(m.lru[:i], m.lru[i+1:]...)
			return
		}
	}
}

func (m *CachedManager) removeContentLRU(id PageID) {
	for i, v := range m.contentLRU {
		if v == id {
			m.contentLRU = append(m.contentLRU[:i], m.contentLRU[i+1:]...)
			return
		}
	}
}

func (m *CachedManager) evictSlot() {
	if len(m.lru) == 0 {
		return
	}
	victim := m.lru[0]
	m.lru = m.lru[1:]
	victimPage := m.slots[victim]
	delete(m.slots, victim)
	m.ctr.SlotEvictions++
	// Retain the baked grid in the content cache for instant re-load.
	m.storeContent(victim, victimPage.Grid)
}

func (m *CachedManager) storeContent(id PageID, grid []float64) {
	if _, ok := m.content[id]; !ok && len(m.content) >= contentCacheCap {
		victim := m.contentLRU[0]
		m.contentLRU = m.contentLRU[1:]
		delete(m.content, victim)
		m.ctr.ContentEvictions++
	}
	if _, ok := m.content[id]; !ok {
		m.contentLRU = append(m.contentLRU, id)
	}
	m.content[id] = grid
}

func (m *CachedManager) Update(cam Camera, frame int) {
	m.InvalidateStale(m.world.Light.Gen)
	want := requestSet(cam, m.world.Light.Gen, 0)
	margin := requestSet(cam, m.world.Light.Gen, marginTiles)
	m.current = want
	m.marginSet = margin

	// Promote uploads from last frame.
	for id := range m.loading {
		m.install(id, frame)
		delete(m.loading, id)
	}

	// Recycle slots for pages outside the conservative margin, but never
	// destroy content: the grid stays in the content cache.
	for id, p := range m.slots {
		if margin[id] {
			p.LastUsedFrame = frame
			m.touchSlotLRU(id)
			continue
		}
		m.storeContent(id, p.Grid)
		delete(m.slots, id)
		m.removeSlotLRU(id)
		m.ctr.SlotEvictions++
	}

	budget := uploadBudget
	for _, id := range orderedRequests(want) {
		if budget == 0 {
			break
		}
		if m.slots[id] != nil || m.loading[id] {
			continue
		}
		if grid, ok := m.content[id]; ok {
			for len(m.slots)+len(m.loading) >= poolSlots {
				if !m.evictLRUMargin(margin) {
					m.ctr.AllocStalls++
					break
				}
			}
			if len(m.slots)+len(m.loading) >= poolSlots {
				continue
			}
			m.slots[id] = &Page{ID: id, Grid: grid, Ready: true, ArrivalFrame: frame, LastUsedFrame: frame}
			m.touchSlotLRU(id)
			m.ctr.CacheHits++
			delete(m.content, id)
			m.removeContentLRU(id)
			continue
		}
		// Pool pressure: evict the least recently used margin page first.
		for len(m.slots)+len(m.loading) >= poolSlots {
			if !m.evictLRUMargin(margin) {
				m.ctr.AllocStalls++
				break
			}
		}
		if len(m.slots)+len(m.loading) >= poolSlots {
			continue
		}
		m.loading[id] = true
		budget--
	}
}

// evictLRUMargin drops the LRU page that is not in the active want set,
// preserving its baked grid in the content cache.
func (m *CachedManager) evictLRUMargin(margin map[PageID]bool) bool {
	for _, id := range m.lru {
		if !margin[id] {
			m.storeContent(id, m.slots[id].Grid)
			delete(m.slots, id)
			m.removeSlotLRU(id)
			m.ctr.SlotEvictions++
			return true
		}
	}
	// All resident pages are inside the margin; evict the LRU one anyway.
	if len(m.lru) == 0 {
		return false
	}
	id := m.lru[0]
	m.storeContent(id, m.slots[id].Grid)
	delete(m.slots, id)
	m.lru = m.lru[1:]
	m.ctr.SlotEvictions++
	return true
}

func (m *CachedManager) install(id PageID, frame int) {
	if grid, ok := m.content[id]; ok {
		m.slots[id] = &Page{ID: id, Grid: grid, Ready: true, ArrivalFrame: frame, LastUsedFrame: frame}
		delete(m.content, id)
		m.removeContentLRU(id)
		m.ctr.CacheHits++
	} else {
		m.slots[id] = bakePage(id, m.world, frame)
		m.ctr.Uploads++
	}
	m.touchSlotLRU(id)
}

func (m *CachedManager) ReadyPage(id PageID) *Page {
	if id.Gen != m.world.Light.Gen {
		m.ctr.StaleReuseBlocked++
		return nil
	}
	return m.slots[id]
}

func (m *CachedManager) Counters() *Counters { return m.ctr }

func (m *CachedManager) ResidentCount() int { return len(m.slots) }

func (m *CachedManager) LoadingCount() int { return len(m.loading) }

func (m *CachedManager) Snapshot() map[PageID]PageState {
	snap := map[PageID]PageState{}
	for id := range m.slots {
		if m.marginSet[id] && !m.current[id] {
			snap[id] = PageMargin
		} else {
			snap[id] = PageReady
		}
	}
	for id := range m.loading {
		snap[id] = PageLoading
	}
	return snap
}

func (m *CachedManager) Resolve(cam Camera, x, y, frame float64) (float64, int, SampleState) {
	return resolveChain(m, m.world, cam, x, y, frame)
}
