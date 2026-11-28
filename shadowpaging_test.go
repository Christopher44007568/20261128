package main

import "testing"

func testWorld() *World {
	return newWorld(makeTrees(42))
}

// Pages baked under different light generations must never be interchangeable:
// the generation is part of the page identity and ReadyPage rejects stale ids.
func TestGenerationIsolation(t *testing.T) {
	w := testWorld()
	mgr := NewCached(w)
	cam := Camera{X: 256, Y: 256}
	mgr.Update(cam, 0)
	mgr.Update(cam, 1)

	w.SwitchLight(1.1, 0.5)
	mgr.Update(cam, 2)

	oldID := PageID{Gen: 0, Level: 1, TX: 4, TY: 4}
	if p := mgr.ReadyPage(oldID); p != nil {
		t.Fatal("stale generation page must not be served after a light switch")
	}
	if mgr.Counters().StaleReuseBlocked == 0 {
		t.Fatal("expected stale reuse attempts to be recorded")
	}
	newID := PageID{Gen: 1, Level: 1, TX: 4, TY: 4}
	_ = mgr.ReadyPage(newID) // must not return a gen-0 page
	for id := range mgr.slots {
		if id.Gen != 1 {
			t.Fatalf("resident page carries stale generation: %+v", id)
		}
	}
}

// Every coarse tile must geometrically contain the finer tiles beneath it,
// which is the structural basis of the conservative fallback chain.
func TestCoarseSuperset(t *testing.T) {
	for l := 1; l < levels; l++ {
		coarse := tileSize(l)
		fine := tileSize(l - 1)
		if coarse != 2*fine {
			t.Fatalf("level %d size %v is not 2x finer size %v", l, coarse, fine)
		}
	}
	// clipmap rings are nested outward.
	for l := 1; l < levels; l++ {
		if clipmapHalf(l) <= clipmapHalf(l-1) {
			t.Fatalf("clipmap ring %d does not contain ring %d", l, l-1)
		}
	}
}

// The cached strategy never performs immediate release: pages leaving the
// viewport persist either as slots (margin) or as content-cache grids.
func TestNoImmediateRelease(t *testing.T) {
	w := testWorld()
	sc := Scenario{Name: "revisit", Path: revisitPath}
	res := Run(sc, w)
	if res.CachedCounters.ImmediateReleases != 0 {
		t.Fatalf("cached strategy released %d pages immediately", res.CachedCounters.ImmediateReleases)
	}
	if res.NaiveCounters.ImmediateReleases == 0 {
		t.Fatal("naive strategy should exhibit immediate releases on a revisit path")
	}
}

// Cached residency should dominate the naive policy on the re-entry path:
// revisits hit the content cache instead of re-uploading.
func TestCacheHitsOnRevisit(t *testing.T) {
	w := testWorld()
	sc := Scenario{Name: "revisit", Path: revisitPath}
	res := Run(sc, w)
	if res.CachedCounters.CacheHits == 0 {
		t.Fatal("expected content-cache hits when the camera revisits pages")
	}
	if res.CachedCounters.Uploads >= res.NaiveCounters.Uploads {
		t.Fatalf("cached uploads %d should be below naive %d",
			res.CachedCounters.Uploads, res.NaiveCounters.Uploads)
	}
}

// The low model must be a coverage superset of the analytic shadow so the
// fallback never shows a lit pixel where the true scene has a shadow.
func TestLowModelConservative(t *testing.T) {
	w := testWorld()
	for i := 0; i < 500; i++ {
		x := float64(i%worldPx) + 0.5
		y := float64(i/worldPx) + 0.5
		if w.analyticShadow(x, y) > 0.9 && w.lowModelShadow(x, y) <= 0 {
			t.Fatalf("low model misses true shadow at (%.1f,%.1f)", x, y)
		}
	}
}

// Full scenario run must produce a metric row per frame and never stall.
func TestScenarioCompletes(t *testing.T) {
	w := testWorld()
	sc := Scenario{
		Name:     "serpentine",
		Path:     serpentinePath,
		Switches: []LightSwitch{{Frame: 40, Angle: 2.0, Elevation: 0.4}},
	}
	res := Run(sc, w)
	if len(res.Metrics) != frameCount {
		t.Fatalf("got %d metric rows, want %d", len(res.Metrics), frameCount)
	}
	for _, m := range res.Metrics {
		if m.CachedResident > poolSlots {
			t.Fatalf("resident pages %d exceed pool %d", m.CachedResident, poolSlots)
		}
	}
}

// A page that becomes ready on the current frame must enter through the
// arrival-blend state so the silhouette eases in instead of popping.
func TestArrivalBlend(t *testing.T) {
	w := testWorld()
	mgr := NewCached(w)
	cam := Camera{X: 256, Y: 256}

	// Frame 0 only queues uploads; frame 1 installs the first ready pages.
	mgr.Update(cam, 0)
	mgr.Update(cam, 1)

	sawBlend := false
	n := viewPx / sampleStep
	for j := 0; j < n && !sawBlend; j++ {
		for i := 0; i < n; i++ {
			wx := cam.X - viewPx/2 + (float64(i)+0.5)*sampleStep
			wy := cam.Y - viewPx/2 + (float64(j)+0.5)*sampleStep
			if _, _, st := mgr.Resolve(cam, wx, wy, 1); st == StateArrivalBlend {
				sawBlend = true
				break
			}
		}
	}
	if !sawBlend {
		t.Fatal("newly ready pages should cross-fade via StateArrivalBlend")
	}

	// After another frame those pages are ordinary ready pages, not blends.
	mgr.Update(cam, 2)
	sawReady := false
	for j := 0; j < n && !sawReady; j++ {
		for i := 0; i < n; i++ {
			wx := cam.X - viewPx/2 + (float64(i)+0.5)*sampleStep
			wy := cam.Y - viewPx/2 + (float64(j)+0.5)*sampleStep
			if _, _, st := mgr.Resolve(cam, wx, wy, 2); st == StateReady {
				sawReady = true
				break
			}
		}
	}
	if !sawReady {
		t.Fatal("settled pages should report StateReady after the blend frame")
	}
}
