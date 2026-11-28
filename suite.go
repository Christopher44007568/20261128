package main

import "fmt"

// runSuite emits the full deliverable set: beauty, 4-channel grid,
// a stacked overlay demo, and the dirty-pixel localization map.
func runSuite(frame *Frame, cam *Camera, w, h int, save func(string, *Canvas)) {
	save("scene_beauty.png", View(frame, ChBeauty))
	save("debug_grid.png", Grid(frame))
	save("overlay_depth_pass.png", Overlay(frame, []Channel{ChDepth, ChPass}))

	// Dirty-pixel localization: re-render with a perturbed scene, diff.
	variant := Render(cam, BuildScene(true), w, h)
	mask := DiffMask(frame, variant, 0.02)
	regions := FindRegions(mask, w, h, 24)
	dirty := 0
	for _, m := range mask {
		if m {
			dirty++
		}
	}
	save("dirty_map.png", DirtyMap(frame, mask, regions))
	fmt.Printf("dirty pixels: %d / %d (%.2f%%), regions: %d\n",
		dirty, len(mask), 100*float64(dirty)/float64(len(mask)), len(regions))
	for i, r := range regions {
		fmt.Printf("  #%d bbox=(%d,%d)-(%d,%d) pixels=%d\n",
			i+1, r.MinX, r.MinY, r.MaxX, r.MaxY, r.Count)
	}
}
