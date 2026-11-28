package main

// BuildDemo returns the meshes, materials and deterministic demo instances.
//
// The scene deliberately mixes:
//   - overlapping cards with distinct depths (occlusion relationships),
//   - alternating and repeated materials (merge opportunities),
//   - edge-touching instances ("擦边对象", retained by inclusive culling),
//   - fully out-of-frustum instances (the only valid culling targets).
func BuildDemo() ([]Mesh, []Material, []Instance) {
	meshes := []Mesh{quadMesh(), triMesh()}
	materials := []Material{
		{Name: "red", Color: [3]uint8{224, 84, 84}},
		{Name: "blue", Color: [3]uint8{74, 154, 232}},
		{Name: "gold", Color: [3]uint8{232, 190, 72}},
		{Name: "green", Color: [3]uint8{92, 202, 118}},
		{Name: "violet", Color: [3]uint8{178, 124, 232}},
	}

	instances := make([]Instance, 0, 36)
	nextID := 0
	add := func(mesh string, material int, center Vec3, half Vec3) {
		instances = append(instances, Instance{
			ID: nextID, Mesh: mesh, Material: material, Center: center, Half: half,
		})
		nextID++
	}

	// Background grid of quads. Materials alternate to create many small batches.
	for row := 0; row < 4; row++ {
		material := row % len(materials)
		for col := 0; col < 6; col++ {
			center := Vec3{
				X: -380 + float64(col)*152,
				Y: -190 + float64(row)*125,
				Z: 90,
			}
			// Rows hold one material, so adjacent submission runs can merge.
			// The third row changes material mid-row to test run boundaries.
			rowMaterial := material
			if row == 2 && col >= 3 {
				rowMaterial = (material + 2) % len(materials)
			}
			add("quad", rowMaterial, center, Vec3{X: 58, Y: 44, Z: 1})
		}
	}

	// Foreground shapes overlap background cards and test depth ordering.
	add("quad", 1, Vec3{X: -180, Y: -20, Z: 40}, Vec3{X: 130, Y: 90, Z: 2})
	// Same material as the previous card but closer: safe merging keeps this
	// order, while global material grouping moves it and changes the frame.
	add("quad", 1, Vec3{X: -90, Y: 40, Z: 20}, Vec3{X: 95, Y: 70, Z: 2})
	add("triangle", 2, Vec3{X: 120, Y: 10, Z: 30}, Vec3{X: 110, Y: 100, Z: 2})
	add("triangle", 3, Vec3{X: 250, Y: -110, Z: 25}, Vec3{X: 90, Y: 80, Z: 2})
	add("quad", 4, Vec3{X: 20, Y: -150, Z: 15}, Vec3{X: 140, Y: 55, Z: 2})

	// Edge-touching instances: bounds contact a frustum plane exactly.
	add("quad", 0, Vec3{X: -480 + 60, Y: -120, Z: 60}, Vec3{X: 60, Y: 45, Z: 1})
	add("quad", 1, Vec3{X: 480 - 55, Y: 150, Z: 60}, Vec3{X: 55, Y: 40, Z: 1})
	add("triangle", 2, Vec3{X: -260, Y: -270 + 50, Z: 55}, Vec3{X: 70, Y: 50, Z: 1})
	add("quad", 3, Vec3{X: 280, Y: 270 - 35, Z: 55}, Vec3{X: 80, Y: 35, Z: 1})
	add("quad", 4, Vec3{X: 360, Y: 0, Z: 100}, Vec3{X: 70, Y: 50, Z: 100})
	add("triangle", 0, Vec3{X: 30, Y: 120, Z: -100}, Vec3{X: 60, Y: 45, Z: 100})

	// Strictly outside the frustum. Inclusive culling must remove only these.
	add("quad", 1, Vec3{X: -480 - 100, Y: 0, Z: 60}, Vec3{X: 40, Y: 40, Z: 1})
	add("triangle", 2, Vec3{X: 620, Y: 350, Z: 60}, Vec3{X: 35, Y: 35, Z: 1})

	return meshes, materials, instances
}

// DemoCamera matches the 960x540 view used by the generated report.
func DemoCamera() Camera {
	return Camera{
		Width:      960,
		Height:     540,
		Left:       -480,
		Right:      480,
		Bottom:     -270,
		Top:        270,
		Near:       0,
		Far:        200,
		Background: [3]uint8{13, 18, 32},
	}
}
