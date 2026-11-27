package render

func DemoCamera() Camera {
	return Camera{
		Position: V3{7.8, 5.4, 10.8},
		Target:   V3{-0.5, 1.25, 0.0},
		Up:       V3{0, 1, 0},
		FovY:     39 * 3.141592653589793 / 180,
	}
}

func MotionCamera() Camera {
	return Camera{
		Position: V3{6.6, 4.15, 9.4},
		Target:   V3{-0.15, 1.05, 1.35},
		Up:       V3{0, 1, 0},
		FovY:     37 * 3.141592653589793 / 180,
	}
}

// DemoScene creates a deliberately awkward occluder set: separated slats,
// a contact plinth, a tall tower, and a beam that can hover at any height.
func DemoScene(beamBottom float64) Scene {
	if beamBottom < 0 {
		beamBottom = 0
	}
	boxes := []Box{
		box(-3.72, 0.00, -2.55, 0.98, 0.44, -0.95, Color{0.62, 0.59, 0.53}),
		box(2.42, 0.00, 1.10, 3.55, 1.15, 2.23, Color{0.48, 0.16, 0.10}),
		box(2.70, 0.00, -1.75, 3.82, 2.90, -0.63, Color{0.38, 0.43, 0.45}),
		box(-4.35, 0.42, 0.18, -2.85, 1.18, 1.68, Color{0.10, 0.28, 0.33}),
		box(-2.55, 0.00, 2.70, -1.62, 0.42, 3.63, Color{0.66, 0.52, 0.26}),
	}
	for i := 0; i < 7; i++ {
		x := -3.55 + float64(i)*0.64
		height := 2.42 + 0.18*float64((i*3)%4)
		material := Color{0.56, 0.18, 0.11}
		if i%2 == 1 {
			material = Color{0.105, 0.265, 0.36}
		}
		boxes = append(boxes, box(x, 0.44, -2.42, x+0.28, 0.44+height, -1.02, material))
	}
	beamColor := Color{0.66, 0.27, 0.055}
	boxes = append(boxes, box(-2.70, beamBottom, 1.78, 1.05, beamBottom+0.28, 2.22, beamColor))

	dir := V3{0.53, -1, 0.37}.Normalize()
	return Scene{Boxes: boxes, LightDir: dir, LightRadius: 3.2}
}

func box(x0, y0, z0, x1, y1, z1 float64, c Color) Box {
	return Box{Min: V3{x0, y0, z0}, Max: V3{x1, y1, z1}, Material: Material{Color: c}}
}
