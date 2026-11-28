package main

func plane(kind PrimKind, offset, normal float64, material Material, tag string) Primitive {
	return Primitive{
		Kind:     kind,
		Offset:   offset,
		Normal:   normal,
		Material: material,
		Tag:      tag,
	}
}

func box(center, half Vec3, material Material, tag string) Primitive {
	return Primitive{
		Kind:     PrimBox,
		Center:   center,
		Half:     half,
		Material: material,
		Tag:      tag,
	}
}

func buildScene() *Scene {
	floorMat := Material{
		Albedo:   Color{0.055, 0.066, 0.070},
		Accent:   Color{0.145, 0.175, 0.180},
		Specular: 0.32, Shininess: 36, Texture: TextureFloor,
	}
	ceilingMat := Material{
		Albedo:   Color{0.025, 0.030, 0.034},
		Accent:   Color{0.050, 0.060, 0.065},
		Specular: 0.08, Shininess: 10, Texture: TexturePanel,
	}
	leftWallMat := Material{
		Albedo:   Color{0.105, 0.078, 0.058},
		Accent:   Color{0.180, 0.135, 0.090},
		Specular: 0.12, Shininess: 12, Texture: TexturePanel,
	}
	rightWallMat := Material{
		Albedo:   Color{0.055, 0.078, 0.088},
		Accent:   Color{0.105, 0.145, 0.155},
		Specular: 0.14, Shininess: 16, Texture: TexturePanel,
	}
	backWallMat := Material{
		Albedo:   Color{0.060, 0.080, 0.090},
		Accent:   Color{0.110, 0.145, 0.155},
		Specular: 0.10, Shininess: 14, Texture: TexturePanel,
	}
	nearWallMat := Material{
		Albedo:   Color{0.20, 0.145, 0.105},
		Accent:   Color{0.34, 0.235, 0.155},
		Specular: 0.08, Shininess: 8, Texture: TextureBrick,
	}
	metalMat := Material{
		Albedo:   Color{0.025, 0.030, 0.032},
		Accent:   Color{0.090, 0.105, 0.105},
		Specular: 0.9, Shininess: 64, Texture: TextureMetal,
	}
	capMat := Material{
		Albedo:   Color{0.045, 0.052, 0.052},
		Accent:   Color{0.12, 0.135, 0.13},
		Specular: 0.75, Shininess: 48, Texture: TextureMetal,
	}

	scene := &Scene{
		Camera: Camera{
			Position:    Vec3{X: 1.15, Y: 1.72, Z: -8.35},
			Target:      Vec3{X: -0.20, Y: 1.94, Z: 4.55},
			Up:          Vec3{Y: 1},
			VerticalFOV: 53,
		},
	}

	scene.Primitives = append(scene.Primitives,
		plane(PrimPlaneY, 0, 1, floorMat, "floor"),
		plane(PrimPlaneY, 6.2, -1, ceilingMat, "ceiling"),
		plane(PrimPlaneX, -5.8, 1, leftWallMat, "left-wall"),
		plane(PrimPlaneX, 5.8, -1, rightWallMat, "right-wall"),
		plane(PrimPlaneZ, 10.5, -1, backWallMat, "back-wall"),
	)

	nearWall := box(
		Vec3{X: -3.15, Y: 1.60, Z: 1.38},
		Vec3{X: 2.65, Y: 1.60, Z: 0.15},
		nearWallMat,
		"near-wall",
	)
	scene.ShadowCasters = append(scene.ShadowCasters, len(scene.Primitives))
	scene.Primitives = append(scene.Primitives, nearWall)

	lamps := []struct {
		x, z      float64
		height    float64
		intensity float64
		color     Color
	}{
		{x: -3.42, z: 4.05, height: 4.05, intensity: 72, color: Color{1.00, 0.46, 0.14}},
		{x: 3.02, z: 2.75, height: 2.70, intensity: 84, color: Color{1.00, 0.66, 0.27}},
		{x: 1.58, z: 7.75, height: 3.75, intensity: 105, color: Color{0.36, 0.68, 1.00}},
	}
	for i, lamp := range lamps {
		tag := "lamp-" + string(rune('A'+i))
		scene.Primitives = append(scene.Primitives,
			box(Vec3{X: lamp.x, Y: 0.055, Z: lamp.z}, Vec3{X: 0.23, Y: 0.055, Z: 0.23}, metalMat, tag+"-base"),
			box(Vec3{X: lamp.x, Y: lamp.height * 0.5, Z: lamp.z}, Vec3{X: 0.043, Y: lamp.height * 0.5, Z: 0.043}, metalMat, tag+"-pole"),
		)
		lanternMat := Material{
			Albedo:    Color{0.12, 0.10, 0.075},
			Accent:    Color{0.25, 0.18, 0.10},
			Emissive:  lamp.color.Scale(5.0),
			Specular:  0.5,
			Shininess: 28,
			Texture:   TexturePlain,
		}
		scene.Primitives = append(scene.Primitives,
			box(
				Vec3{X: lamp.x, Y: lamp.height + 0.16, Z: lamp.z},
				Vec3{X: 0.145, Y: 0.16, Z: 0.145},
				lanternMat,
				tag+"-lantern",
			),
			box(
				Vec3{X: lamp.x, Y: lamp.height + 0.345, Z: lamp.z},
				Vec3{X: 0.21, Y: 0.045, Z: 0.21},
				capMat,
				tag+"-cap",
			),
		)
		scene.Lights = append(scene.Lights, PointLight{
			Position:  Vec3{X: lamp.x, Y: lamp.height + 0.16, Z: lamp.z},
			Color:     lamp.color,
			Intensity: lamp.intensity,
			Radius:    0.16,
		})
	}

	return scene
}
