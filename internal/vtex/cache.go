package vtex

import (
	"fmt"
	"sort"
)

type Outcome string

const (
	Hit            Outcome = "hit"
	MissFallback   Outcome = "miss-fallback"
	MissNoFallback Outcome = "miss-no-fallback"
)

type Page struct {
	Key            Key
	Bytes          int
	LoadedFrame    int
	LastTouchFrame int
	Pinned         bool
}

type PendingLoad struct {
	Key            Key
	RequestedFrame int
	ReadyFrame     int
}

type PageHistory struct {
	Key              Key
	LoadCount        int
	EvictCount       int
	LastLoadedFrame  int
	LastEvictedFrame int
}

type Eviction struct {
	Seq            int
	Frame          int
	Key            Key
	Bytes          int
	RefCount       int
	LastTouchFrame int
}

type Event struct {
	Seq           int
	Frame         int
	Kind          string
	Key           Key
	Detail        string
	ResidentBytes int
	PendingBytes  int
}

type Sample struct {
	Seq               int
	Frame             int
	Label             string
	ResidentBytes     int
	PendingBytes      int
	ReferencedBytes   int
	UnreferencedBytes int
	PinnedBytes       int
	ResidentPages     int
	PendingPages      int
	PinnedPages       int
}

type Fallback struct {
	Requested Key
	Used      Key
}

type RequestResult struct {
	Requested Key
	Used      Key
	Outcome   Outcome
}

type FrameReport struct {
	Frame             int
	Label             string
	Requests          []Key
	Hits              []Key
	Misses            []Key
	Fallbacks         []Fallback
	Used              []Key
	Evictions         []Key
	ResidentBytes     int
	PendingBytes      int
	ReferencedPages   int
	UnreferencedPages int
}

func (r FrameReport) HitCount() int      { return len(r.Hits) }
func (r FrameReport) MissCount() int     { return len(r.Misses) }
func (r FrameReport) FallbackCount() int { return len(r.Fallbacks) }

type Stats struct {
	ResidentPages     int
	PendingPages      int
	ResidentBytes     int
	PendingBytes      int
	ReferencedPages   int
	UnreferencedPages int
	PinnedPages       int
	ReferencedBytes   int
	UnreferencedBytes int
	PinnedBytes       int
}

type PageState string

const (
	PageReferenced PageState = "referenced"
	PageStale      PageState = "stale"
	PagePinned     PageState = "pinned"
	PagePending    PageState = "pending"
	PageEvicted    PageState = "evicted"
	PageCold       PageState = "cold"
)

type PageView struct {
	Key              Key
	State            PageState
	Refs             int
	Pinned           bool
	LoadedFrame      int
	LastTouchFrame   int
	LoadCount        int
	EvictCount       int
	LastEvictedFrame int
}

type Cache struct {
	tex      Texture
	capacity int

	pages   map[Key]*Page
	pending map[Key]*PendingLoad
	history map[Key]*PageHistory
	refs    map[Key]int

	frame     int
	seq       int
	events    []Event
	samples   []Sample
	evictions []Eviction
	frames    []FrameReport

	current *FrameReport
	lookups map[Key]RequestResult
}

func NewCache(tex Texture, capacityBytes int) *Cache {
	return &Cache{
		tex:      tex,
		capacity: capacityBytes,
		pages:    make(map[Key]*Page),
		pending:  make(map[Key]*PendingLoad),
		history:  make(map[Key]*PageHistory),
		refs:     make(map[Key]int),
		frame:    -1,
		lookups:  make(map[Key]RequestResult),
	}
}

func (c *Cache) CapacityBytes() int { return c.capacity }
func (c *Cache) Texture() Texture   { return c.tex }

func (c *Cache) Warm(keys []Key) {
	c.warm(keys, false)
}

// WarmPinned loads a page synchronously and protects it from capacity eviction.
// The demo uses this for the parent-mip fallback tail.
func (c *Cache) WarmPinned(keys []Key) {
	c.warm(keys, true)
}

func (c *Cache) warm(keys []Key, pinned bool) {
	for _, key := range keys {
		if page, ok := c.pages[key]; ok {
			page.Pinned = page.Pinned || pinned
			continue
		}
		c.loadPage(key, "prewarm", pinned)
		c.evictToCapacity()
	}
	c.recordSample(-1, "warm")
}

// BeginFrame resets the reference set, reserves every page needed by the new
// UV set, then services arrivals. Reserving first protects a page that arrives
// during this frame from being selected as an eviction victim before sampling.
func (c *Cache) BeginFrame(frame int, label string, desired []Key) {
	if c.current != nil {
		panic("BeginFrame called before EndFrame")
	}
	c.frame = frame
	c.current = &FrameReport{Frame: frame, Label: label}
	c.lookups = make(map[Key]RequestResult)
	c.refs = make(map[Key]int)
	seen := make(map[Key]struct{}, len(desired))
	for _, key := range desired {
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		c.refs[key] = 1
		if _, resident := c.pages[key]; resident {
			continue
		}
		if _, queued := c.pending[key]; queued {
			continue
		}
		c.pending[key] = &PendingLoad{
			Key:            key,
			RequestedFrame: frame,
			ReadyFrame:     frame + 1,
		}
		c.event("miss", key, "page queued for next frame")
	}
	c.serviceLoads()
	c.recordSample(frame, "begin")
}

func (c *Cache) Request(key Key) RequestResult {
	if c.current == nil {
		panic("Request called outside a frame")
	}
	if got, ok := c.lookups[key]; ok {
		return got
	}

	result := RequestResult{Requested: key}
	c.current.Requests = append(c.current.Requests, key)
	if page := c.pages[key]; page != nil {
		c.touch(page)
		result.Used = key
		result.Outcome = Hit
		c.current.Hits = append(c.current.Hits, key)
		c.current.Used = append(c.current.Used, key)
	} else {
		c.current.Misses = append(c.current.Misses, key)
		if _, queued := c.pending[key]; !queued {
			c.pending[key] = &PendingLoad{
				Key:            key,
				RequestedFrame: c.frame,
				ReadyFrame:     c.frame + 1,
			}
			c.event("miss", key, "page queued for next frame")
		}
		for _, ancestor := range key.Ancestors() {
			if page := c.pages[ancestor]; page != nil {
				c.touch(page)
				result.Used = ancestor
				result.Outcome = MissFallback
				c.current.Fallbacks = append(c.current.Fallbacks, Fallback{
					Requested: key,
					Used:      ancestor,
				})
				c.current.Used = append(c.current.Used, ancestor)
				break
			}
		}
		if result.Outcome == "" {
			result.Outcome = MissNoFallback
			c.event("miss-no-fallback", key, "no resident ancestor")
		}
	}
	c.lookups[key] = result
	return result
}

func (c *Cache) EndFrame() {
	if c.current == nil {
		panic("EndFrame called outside a frame")
	}
	stats := c.Stats()
	c.current.ResidentBytes = stats.ResidentBytes
	c.current.PendingBytes = stats.PendingBytes
	c.current.ReferencedPages = stats.ReferencedPages
	c.current.UnreferencedPages = stats.UnreferencedPages
	c.recordSample(c.frame, "end")
	c.frames = append(c.frames, *c.current)
	c.current = nil
	c.lookups = make(map[Key]RequestResult)
	c.refs = make(map[Key]int)
}

func (c *Cache) Stats() Stats {
	var out Stats
	out.ResidentPages = len(c.pages)
	out.PendingPages = len(c.pending)
	for key, page := range c.pages {
		out.ResidentBytes += page.Bytes
		if c.refs[key] > 0 {
			out.ReferencedPages++
			out.ReferencedBytes += page.Bytes
		} else if page.Pinned {
			out.PinnedPages++
			out.PinnedBytes += page.Bytes
		} else {
			out.UnreferencedPages++
			out.UnreferencedBytes += page.Bytes
		}
	}
	out.PendingBytes = len(c.pending) * c.tex.PageBytes()
	return out
}

func (c *Cache) RefCount(key Key) int { return c.refs[key] }

func (c *Cache) PageView(key Key) PageView {
	hist := c.History(key)
	view := PageView{
		Key:              key,
		Refs:             c.refs[key],
		LoadedFrame:      -1,
		LastTouchFrame:   -1,
		LoadCount:        hist.LoadCount,
		EvictCount:       hist.EvictCount,
		LastEvictedFrame: -1,
	}
	if hist.EvictCount > 0 {
		view.LastEvictedFrame = hist.LastEvictedFrame
	}
	if _, pending := c.pending[key]; pending {
		view.State = PagePending
		return view
	}
	if page, resident := c.pages[key]; resident {
		view.Pinned = page.Pinned
		view.LoadedFrame = page.LoadedFrame
		view.LastTouchFrame = page.LastTouchFrame
		switch {
		case c.refs[key] > 0:
			view.State = PageReferenced
		case page.Pinned:
			view.State = PagePinned
		default:
			view.State = PageStale
		}
		return view
	}
	if hist.EvictCount > 0 {
		view.State = PageEvicted
	} else {
		view.State = PageCold
	}
	return view
}

func (c *Cache) IsResident(key Key) bool {
	_, ok := c.pages[key]
	return ok
}

func (c *Cache) IsPending(key Key) bool {
	_, ok := c.pending[key]
	return ok
}

func (c *Cache) Frames() []FrameReport {
	out := make([]FrameReport, len(c.frames))
	copy(out, c.frames)
	return out
}

func (c *Cache) Events() []Event {
	out := make([]Event, len(c.events))
	copy(out, c.events)
	return out
}

func (c *Cache) Samples() []Sample {
	out := make([]Sample, len(c.samples))
	copy(out, c.samples)
	return out
}

func (c *Cache) Evictions() []Eviction {
	out := make([]Eviction, len(c.evictions))
	copy(out, c.evictions)
	return out
}

func (c *Cache) History(key Key) PageHistory {
	if got := c.history[key]; got != nil {
		return *got
	}
	return PageHistory{Key: key}
}

func (c *Cache) ResidentKeys() []Key {
	keys := make([]Key, 0, len(c.pages))
	for key := range c.pages {
		keys = append(keys, key)
	}
	sortKeys(keys)
	return keys
}

func (c *Cache) PendingKeys() []Key {
	keys := make([]Key, 0, len(c.pending))
	for key := range c.pending {
		keys = append(keys, key)
	}
	sortKeys(keys)
	return keys
}

func (c *Cache) serviceLoads() {
	due := make([]Key, 0)
	for _, load := range c.pending {
		if load.ReadyFrame <= c.frame {
			due = append(due, load.Key)
		}
	}
	sortKeys(due)
	for _, key := range due {
		delete(c.pending, key)
		c.loadPage(key, fmt.Sprintf("arrived for frame %d", c.frame), false)
		c.evictToCapacity()
	}
}

func (c *Cache) loadPage(key Key, detail string, pinned bool) {
	if _, exists := c.pages[key]; exists {
		return
	}
	page := &Page{
		Key:            key,
		Bytes:          c.tex.PageBytes(),
		LoadedFrame:    c.frame,
		LastTouchFrame: -1,
		Pinned:         pinned,
	}
	c.pages[key] = page
	hist := c.history[key]
	if hist == nil {
		hist = &PageHistory{Key: key}
		c.history[key] = hist
	}
	hist.LoadCount++
	hist.LastLoadedFrame = c.frame
	c.event("load", key, detail)
	c.recordSample(c.frame, "load "+key.String())
}

func (c *Cache) touch(page *Page) {
	c.refs[page.Key] = 1
	page.LastTouchFrame = c.frame
}

func (c *Cache) evictToCapacity() {
	for c.Stats().ResidentBytes > c.capacity {
		victim := c.chooseVictim()
		if victim == nil {
			c.event("capacity-stall", Key{}, "all resident pages are referenced")
			return
		}
		c.refs[victim.Key] = 0
		delete(c.pages, victim.Key)
		c.evictions = append(c.evictions, Eviction{
			Seq:            c.nextSeq(),
			Frame:          c.frame,
			Key:            victim.Key,
			Bytes:          victim.Bytes,
			RefCount:       0,
			LastTouchFrame: victim.LastTouchFrame,
		})
		if c.current != nil {
			c.current.Evictions = append(c.current.Evictions, victim.Key)
		}
		hist := c.history[victim.Key]
		if hist == nil {
			hist = &PageHistory{Key: victim.Key}
			c.history[victim.Key] = hist
		}
		hist.EvictCount++
		hist.LastEvictedFrame = c.frame
		c.event("evict", victim.Key, "zero-reference victim selected")
		c.recordSample(c.frame, "evict "+victim.Key.String())
	}
}

func (c *Cache) chooseVictim() *Page {
	var candidates []*Page
	for key, page := range c.pages {
		if c.refs[key] == 0 && !page.Pinned && page.LoadedFrame != c.frame {
			candidates = append(candidates, page)
		}
	}
	if len(candidates) == 0 {
		for key, page := range c.pages {
			if c.refs[key] == 0 && !page.Pinned {
				candidates = append(candidates, page)
			}
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.LastTouchFrame != b.LastTouchFrame {
			return a.LastTouchFrame < b.LastTouchFrame
		}
		if a.LoadedFrame != b.LoadedFrame {
			return a.LoadedFrame < b.LoadedFrame
		}
		return keyLess(a.Key, b.Key)
	})
	return candidates[0]
}

func (c *Cache) recordSample(frame int, label string) {
	stats := c.Stats()
	c.samples = append(c.samples, Sample{
		Seq:               c.nextSeq(),
		Frame:             frame,
		Label:             label,
		ResidentBytes:     stats.ResidentBytes,
		PendingBytes:      stats.PendingBytes,
		ReferencedBytes:   stats.ReferencedBytes,
		UnreferencedBytes: stats.UnreferencedBytes,
		PinnedBytes:       stats.PinnedBytes,
		ResidentPages:     stats.ResidentPages,
		PendingPages:      stats.PendingPages,
		PinnedPages:       stats.PinnedPages,
	})
}

func (c *Cache) event(kind string, key Key, detail string) {
	stats := c.Stats()
	c.events = append(c.events, Event{
		Seq:           c.nextSeq(),
		Frame:         c.frame,
		Kind:          kind,
		Key:           key,
		Detail:        detail,
		ResidentBytes: stats.ResidentBytes,
		PendingBytes:  stats.PendingBytes,
	})
}

func (c *Cache) nextSeq() int {
	c.seq++
	return c.seq
}

func sortKeys(keys []Key) {
	sort.Slice(keys, func(i, j int) bool { return keyLess(keys[i], keys[j]) })
}

func keyLess(a, b Key) bool {
	if a.Texture != b.Texture {
		return a.Texture < b.Texture
	}
	if a.Mip != b.Mip {
		return a.Mip < b.Mip
	}
	if a.Y != b.Y {
		return a.Y < b.Y
	}
	return a.X < b.X
}
