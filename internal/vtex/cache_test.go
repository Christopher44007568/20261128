package vtex

import "testing"

func TestParentChain(t *testing.T) {
	key := Key{Texture: 2, Mip: 0, X: 7, Y: 3}
	got := key.Ancestors()
	want := []Key{
		{Texture: 2, Mip: 1, X: 3, Y: 1},
		{Texture: 2, Mip: 2, X: 1, Y: 0},
	}
	if len(got) != len(want) {
		t.Fatalf("ancestor count = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ancestor[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestMissingPageFallsBackOnlyToAncestor(t *testing.T) {
	tex := DemoTexture()
	cache := NewCache(tex, 32*tex.PageBytes())
	root := Key{Texture: tex.ID, Mip: MaxMip, X: 0, Y: 0}
	oldLeaf := Key{Texture: tex.ID, Mip: 0, X: 0, Y: 0}
	newLeaf := Key{Texture: tex.ID, Mip: 0, X: 3, Y: 3}

	cache.WarmPinned([]Key{root})
	cache.Warm([]Key{oldLeaf})
	cache.BeginFrame(0, "old view", []Key{oldLeaf})
	if got := cache.Request(oldLeaf); got.Outcome != Hit {
		t.Fatalf("old leaf outcome = %s, want hit", got.Outcome)
	}
	cache.EndFrame()

	cache.BeginFrame(1, "new view", []Key{newLeaf})
	got := cache.Request(newLeaf)
	if got.Outcome != MissFallback {
		t.Fatalf("new leaf outcome = %s, want miss-fallback", got.Outcome)
	}
	if got.Used != root {
		t.Fatalf("fallback used %v, want root ancestor %v", got.Used, root)
	}
	if got.Used == oldLeaf || got.Used.Mip != MaxMip {
		t.Fatalf("stale leaf was used for new UV: %v", got.Used)
	}
	if !cache.IsResident(oldLeaf) {
		t.Fatal("old leaf should still be resident before pressure, but must not be sampled")
	}
	if cache.RefCount(oldLeaf) != 0 {
		t.Fatalf("old leaf refs = %d, want 0", cache.RefCount(oldLeaf))
	}
	cache.EndFrame()
}

func TestEvictionUsesZeroReferenceVictims(t *testing.T) {
	tex := DemoTexture()
	cache := NewCache(tex, 2*tex.PageBytes())
	a := Key{Texture: tex.ID, Mip: 0, X: 0, Y: 0}
	b := Key{Texture: tex.ID, Mip: 0, X: 1, Y: 0}
	c := Key{Texture: tex.ID, Mip: 0, X: 2, Y: 0}

	cache.BeginFrame(0, "request two", []Key{a, b})
	cache.Request(a)
	cache.Request(b)
	cache.EndFrame()
	cache.BeginFrame(1, "arrive two", []Key{a, b})
	if got := cache.Request(a); got.Outcome != Hit {
		t.Fatalf("a outcome = %s, want hit", got.Outcome)
	}
	if got := cache.Request(b); got.Outcome != Hit {
		t.Fatalf("b outcome = %s, want hit", got.Outcome)
	}
	cache.EndFrame()
	cache.BeginFrame(2, "request third", []Key{c})
	cache.Request(c)
	cache.EndFrame()
	cache.BeginFrame(3, "arrive third", []Key{c})
	if got := cache.Request(c); got.Outcome != Hit {
		t.Fatalf("c outcome = %s, want hit after arrival", got.Outcome)
	}
	cache.EndFrame()

	evictions := cache.Evictions()
	if len(evictions) != 1 {
		t.Fatalf("eviction count = %d, want 1", len(evictions))
	}
	if evictions[0].RefCount != 0 {
		t.Fatalf("evicted page refs = %d, want 0", evictions[0].RefCount)
	}
	if !cache.IsResident(c) {
		t.Fatal("new page should be resident")
	}
	if got := cache.Stats().ResidentBytes; got > cache.CapacityBytes() {
		t.Fatalf("resident bytes = %d, capacity = %d", got, cache.CapacityBytes())
	}
}

func TestPendingPageArrivesAtNextFrame(t *testing.T) {
	tex := DemoTexture()
	cache := NewCache(tex, 8*tex.PageBytes())
	key := Key{Texture: tex.ID, Mip: 0, X: 2, Y: 2}

	cache.BeginFrame(10, "miss", []Key{key})
	if got := cache.Request(key); got.Outcome != MissNoFallback {
		t.Fatalf("first outcome = %s, want miss-no-fallback", got.Outcome)
	}
	if cache.IsResident(key) {
		t.Fatal("page became resident in the same frame")
	}
	cache.EndFrame()

	cache.BeginFrame(11, "arrival", []Key{key})
	if got := cache.Request(key); got.Outcome != Hit {
		t.Fatalf("second outcome = %s, want hit", got.Outcome)
	}
	cache.EndFrame()
}

func TestThreeFrameScenarioReclaimsRetiredLeaves(t *testing.T) {
	tex := DemoTexture()
	cache := NewCache(tex, 14*tex.PageBytes())
	cameras := DemoCameras()
	var parents []Key
	for mip := 1; mip <= MaxMip; mip++ {
		nx, ny, _ := tex.PagesAt(mip)
		for y := 0; y < ny; y++ {
			for x := 0; x < nx; x++ {
				key, _ := tex.KeyAt(mip, x, y)
				parents = append(parents, key)
			}
		}
	}
	cache.WarmPinned(parents)
	first := VisiblePages(tex, cameras[0])
	cache.Warm(first)

	for frame, camera := range cameras {
		visible := VisiblePages(tex, camera)
		cache.BeginFrame(frame, camera.Name, visible)
		for _, key := range visible {
			result := cache.Request(key)
			if frame == 1 && result.Outcome == MissFallback {
				if !key.HasAncestor(result.Used) {
					t.Fatalf("fallback %s -> %s is not an ancestor", key, result.Used)
				}
			}
			if frame == 2 && result.Outcome != Hit {
				t.Fatalf("frame 2 page %s outcome = %s, want hit", key, result.Outcome)
			}
		}
		if frame == 1 {
			if cache.Stats().PendingPages == 0 {
				t.Fatal("new pages should be pending during frame 1")
			}
			if cache.Stats().UnreferencedPages != 5 {
				t.Fatalf("stale page count = %d, want 5", cache.Stats().UnreferencedPages)
			}
		}
		cache.EndFrame()
	}

	final := make(map[Key]bool)
	for _, key := range VisiblePages(tex, cameras[2]) {
		final[key] = true
	}
	evicted := 0
	for _, key := range first {
		if final[key] {
			continue
		}
		evicted++
		if cache.IsResident(key) {
			t.Fatalf("retired page %s is still resident", key)
		}
	}
	if evicted != 5 {
		t.Fatalf("retired leaf count = %d, want 5", evicted)
	}
	if len(cache.Evictions()) != evicted {
		t.Fatalf("evictions = %d, want %d", len(cache.Evictions()), evicted)
	}
}
