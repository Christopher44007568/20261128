package main

// resolveChain serves one viewport sample for either manager.
//
// Order of preference:
//  1. the exact ring page for the sample's ideal clipmap level;
//  2. the nearest coarser ready page whose tile geometrically contains the
//     sample (coarse tiles are exact supersets of fine tiles, so this never
//     changes the silhouette topology, only its sharpness);
//  3. the blurry low-poly model when no page is available at all.
//
// A page that became ready on this frame is cross-faded with the previous
// coarse/low result for one frame so the new silhouette eases in instead of
// popping ("新页面到达前后轮廓连续").
func resolveChain(mgr Manager, w *World, cam Camera, x, y, frame float64) (float64, int, SampleState) {
	l := idealLevel(cam, x, y)

	// Remember the fallback answer so an arriving fine page can blend with it.
	fallbackShade, fallbackLevel, fallbackState := w.lowModelShadow(x, y), levels, StateLowModel
	foundFallback := false

	if exact := lookupPage(mgr, w, l, x, y); exact != nil {
		shade := exact.sample(x, y)
		if float64(exact.ArrivalFrame) == frame {
			if foundFallback {
				blended := 0.5*shade + 0.5*fallbackShade
				return blended, l, StateArrivalBlend
			}
			// First frame of the whole scenario: nothing existed before.
			return shade, l, StateArrivalBlend
		}
		return shade, l, StateReady
	}

	// Walk coarser levels for a conservative containing page.
	for cl := l + 1; cl < levels; cl++ {
		p := lookupPage(mgr, w, cl, x, y)
		if p != nil {
			fallbackShade = p.sample(x, y)
			fallbackLevel = cl
			fallbackState = StateCoarseFallback
			foundFallback = true
			break
		}
	}
	return fallbackShade, fallbackLevel, fallbackState
}

// lookupPage returns the ready page of the given level covering (x,y),
// honoring generation via the manager's ReadyPage guard.
func lookupPage(mgr Manager, w *World, level int, x, y float64) *Page {
	size := tileSize(level)
	tx := int(x / size)
	ty := int(y / size)
	if tx < 0 || ty < 0 || tx >= tileCount(level) || ty >= tileCount(level) {
		return nil
	}
	return mgr.ReadyPage(PageID{Gen: w.Light.Gen, Level: level, TX: tx, TY: ty})
}
