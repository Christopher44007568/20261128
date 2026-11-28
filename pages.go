package main

import "math"

// PageID uniquely identifies a shadow page. The light generation is part of
// the identity: a page baked under light G0 can never satisfy a G1 request.
type PageID struct {
	Gen, Level, TX, TY int
}

const pageCells = 8

// Page is one baked shadow page: an 8x8 coverage grid sampled from the
// analytic shadow model under the light generation recorded in its ID.
type Page struct {
	ID            PageID
	Grid          []float64
	Ready         bool
	ArrivalFrame  int
	LastUsedFrame int
}

func tileSize(level int) float64 { return float64(tileBase << level) }

func tileCount(level int) int { return worldPx / (tileBase << level) }

// bakePage samples the ground-truth analytic shadow on the page footprint.
func bakePage(id PageID, w *World, frame int) *Page {
	size := tileSize(id.Level)
	x0 := float64(id.TX) * size
	y0 := float64(id.TY) * size
	grid := make([]float64, pageCells*pageCells)
	step := size / pageCells
	for j := 0; j < pageCells; j++ {
		for i := 0; i < pageCells; i++ {
			x := x0 + (float64(i)+0.5)*step
			y := y0 + (float64(j)+0.5)*step
			grid[j*pageCells+i] = w.analyticShadow(x, y)
		}
	}
	return &Page{ID: id, Grid: grid, Ready: true, ArrivalFrame: frame, LastUsedFrame: frame}
}

// Sample bilinearly reads the page coverage at a world point.
func (p *Page) sample(x, y float64) float64 {
	size := tileSize(p.ID.Level)
	fx := clamp((x-float64(p.ID.TX)*size)/size, 0, 1) * pageCells
	fy := clamp((y-float64(p.ID.TY)*size)/size, 0, 1) * pageCells
	x0 := minInt(int(fx), pageCells-1)
	y0 := minInt(int(fy), pageCells-1)
	x1 := minInt(x0+1, pageCells-1)
	y1 := minInt(y0+1, pageCells-1)
	tx := fx - float64(x0)
	ty := fy - float64(y0)
	v00 := p.Grid[y0*pageCells+x0]
	v10 := p.Grid[y0*pageCells+x1]
	v01 := p.Grid[y1*pageCells+x0]
	v11 := p.Grid[y1*pageCells+x1]
	return (1-tx)*(1-ty)*v00 + tx*(1-ty)*v10 + (1-tx)*ty*v01 + tx*ty*v11
}

// levelHalf is the half extent (in world px) of the square window serviced
// by a clipmap level. The windows are nested and each ring covers only the
// band between two consecutive windows. Footprints still double per level
// (tileSize), so a coarse page is always a strict geometric superset of the
// fine pages beneath it. The band widths are chosen so the total requested
// page count stays well inside the physical pool.
func levelHalf(level int) float64 {
	halves := [levels]float64{40, 56, 80, 104, 152, 216}
	return halves[level]
}

// clipmapHalf is retained for callers that need a level's outer reach.
func clipmapHalf(level int) float64 { return levelHalf(level) }

// requestSet returns the pages needed for a camera view. With margin>0 the
// rectangles are expanded (conservative residency) so pages stay resident
// before they cross into the visible viewport.
func requestSet(cam Camera, gen, marginTiles int) map[PageID]bool {
	set := map[PageID]bool{}
	for l := 0; l < levels; l++ {
		half := levelHalf(l) + float64(marginTiles)*tileSize(l)
		inner := 0.0
		if l > 0 {
			inner = levelHalf(l - 1)
		}
		size := tileSize(l)
		n := tileCount(l)
		x0 := maxInt(0, int(math.Floor((cam.X-half)/size)))
		x1 := minInt(n-1, int(math.Floor((cam.X+half)/size)))
		y0 := maxInt(0, int(math.Floor((cam.Y-half)/size)))
		y1 := minInt(n-1, int(math.Floor((cam.Y+half)/size)))
		for ty := y0; ty <= y1; ty++ {
			for tx := x0; tx <= x1; tx++ {
				// Keep only tiles whose rectangle reaches the ring band. The
				// inner square is fully covered by finer levels, so a tile
				// belongs to this ring unless it lies wholly inside inner.
				tileLeft := float64(tx) * size
				tileTop := float64(ty) * size
				insideInner := tileLeft >= cam.X-inner &&
					tileLeft+size <= cam.X+inner &&
					tileTop >= cam.Y-inner &&
					tileTop+size <= cam.Y+inner
				if insideInner {
					continue
				}
				set[PageID{Gen: gen, Level: l, TX: tx, TY: ty}] = true
			}
		}
	}
	return set
}

// idealLevel picks the clipmap ring responsible for a viewport sample.
func idealLevel(cam Camera, x, y float64) int {
	d := math.Max(math.Abs(x-cam.X), math.Abs(y-cam.Y))
	l := 0
	for l < levels-1 && d > clipmapHalf(l) {
		l++
	}
	return l
}

// Counters accumulates paging statistics for one strategy over a scenario.
type Counters struct {
	Uploads           int
	CacheHits         int
	SlotEvictions     int
	ContentEvictions  int
	ImmediateReleases int
	StaleReuseBlocked int
	AllocStalls       int
	FallbackByLevel   map[int]int
	LowModelSamples   int
}

func newCounters() *Counters {
	return &Counters{FallbackByLevel: map[int]int{}}
}

const uploadBudget = 8

// Manager is the residency strategy behind one rendered panel.
type Manager interface {
	Update(cam Camera, frame int)
	// ReadyPage returns the ready page for an ID, or nil.
	ReadyPage(id PageID) *Page
	// Resolve serves one sample, walking the conservative coarse fallback
	// chain before giving up to the low model.
	Resolve(cam Camera, x, y, frame float64) (shade float64, level int, state SampleState)
	Counters() *Counters
	ResidentCount() int
	LoadingCount() int
	Snapshot() map[PageID]PageState
	InvalidateStale(gen int)
}

type SampleState int

const (
	StateReady SampleState = iota
	StateCoarseFallback
	StateLowModel
	StateArrivalBlend
)

// PageState drives the residency diagrams and frame page labels.
type PageState int

const (
	PageMissing PageState = iota
	PageLoading
	PageReady
	PageMargin
)
