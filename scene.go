package main

type SceneLayout struct {
	Resolution int
	X0         int
	X1         int
	Y0         int
	Y1         int
	Z0         int
	Z1         int
}

func BuildDemoScene(depth int) *Octree {
	resolution := 1 << depth
	n := float64(resolution)
	x0 := resolution / 6
	x1 := resolution - 1 - x0
	y0 := resolution / 12
	y1 := resolution - 1 - y0
	z0 := x0
	z1 := x1
	if x0 < 1 {
		x0 = 1
	}
	if x1 >= resolution-1 {
		x1 = resolution - 2
	}
	if y0 < 1 {
		y0 = 1
	}
	if y1 >= resolution-1 {
		y1 = resolution - 2
	}
	layout := SceneLayout{
		Resolution: resolution,
		X0:         x0,
		X1:         x1,
		Y0:         y0,
		Y1:         y1,
		Z0:         z0,
		Z1:         z1,
	}
	center := n * 0.5
	coreRadius := n * 0.105
	coreRadius2 := coreRadius * coreRadius
	columnRadius := n * 0.026
	columnRadius2 := columnRadius * columnRadius

	occupied := func(i, j, k int) bool {
		if i < layout.X0 || i > layout.X1 || j < layout.Y0 || j > layout.Y1 || k < layout.Z0 || k > layout.Z1 {
			return false
		}
		outer := i == layout.X0 || i == layout.X1 || j == layout.Y0 || j == layout.Y1 || k == layout.Z0 || k == layout.Z1
		if outer {
			window := k == layout.Z0 &&
				i > resolution/3 && i < resolution*2/3 &&
				j > resolution/3 && j < resolution*2/3
			return !window
		}
		dx := float64(i) + 0.5 - center
		dy := float64(j) + 0.5 - center*1.08
		dz := float64(k) + 0.5 - center
		if dx*dx+dy*dy+dz*dz <= coreRadius2 {
			return true
		}
		if dx*dx+dz*dz <= columnRadius2 && float64(j) < center*1.08 {
			return true
		}
		return false
	}

	material := func(i, j, k int) Material {
		dx := float64(i) + 0.5 - center
		dy := float64(j) + 0.5 - center*1.08
		dz := float64(k) + 0.5 - center
		if dx*dx+dy*dy+dz*dz <= coreRadius2 && !onOuterWall(layout, i, j, k) {
			return Material{R: 238, G: 174, B: 67}
		}
		if dx*dx+dz*dz <= columnRadius2 && float64(j) < center*1.08 && !onOuterWall(layout, i, j, k) {
			return Material{R: 92, G: 108, B: 124}
		}
		switch {
		case i == layout.X0 || i == layout.X1:
			return Material{R: 205, G: 104, B: 74}
		case k == layout.Z0 || k == layout.Z1:
			return Material{R: 65, G: 136, B: 190}
		default:
			return Material{R: 72, G: 170, B: 146}
		}
	}

	return BuildOctree(depth, Box{Min: V(0, 0, 0), Max: V(1, 1, 1)}, occupied, material)
}

func onOuterWall(layout SceneLayout, i, j, k int) bool {
	return i == layout.X0 || i == layout.X1 ||
		j == layout.Y0 || j == layout.Y1 ||
		k == layout.Z0 || k == layout.Z1
}

func CutPlaneForScene() ClipPlane {
	return ClipPlane{
		Enabled: true,
		Normal:  V(1, 0, -1).Normalize(),
		Offset:  0.24,
	}
}
