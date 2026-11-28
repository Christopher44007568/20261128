package ssr

// DefaultScene builds the demo scene used by every render in this module.
//
// Layout (y is up, floor at y=0):
//   - dark, highly reflective floor (the SSR receiver),
//   - back wall that occludes anything behind it,
//   - three spheres and a cube as reflectors,
//   - a thin tall slab placed between the red sphere and camera. The slab is
//     the anti-attraction test: its screen footprint overlaps the sphere's
//     reflection ray, and without the thickness guard the ray snaps onto it.
func DefaultScene() *Scene {
	floor := &Material{
		Name: "polished floor", Albedo: Vec3{0.05, 0.07, 0.10},
		Roughness: 0.18, Metalness: 0.35, Reflectivity: 0.72,
	}
	wall := &Material{
		Name: "back wall", Albedo: Vec3{0.10, 0.12, 0.15},
		Roughness: 0.8, Metalness: 0.0, Reflectivity: 0.08,
	}
	teal := &Material{
		Name: "teal sphere", Albedo: Vec3{0.05, 0.62, 0.60},
		Roughness: 0.25, Metalness: 0.1, Reflectivity: 0.35,
	}
	coral := &Material{
		Name: "coral sphere", Albedo: Vec3{0.85, 0.28, 0.25},
		Roughness: 0.22, Metalness: 0.1, Reflectivity: 0.35,
	}
	amber := &Material{
		Name: "amber sphere", Albedo: Vec3{0.95, 0.68, 0.18},
		Roughness: 0.3, Metalness: 0.05, Reflectivity: 0.3,
	}
	violet := &Material{
		Name: "violet cube", Albedo: Vec3{0.30, 0.12, 0.62},
		Roughness: 0.35, Metalness: 0.05, Reflectivity: 0.25,
	}
	slab := &Material{
		Name: "foreground slab", Albedo: Vec3{0.06, 0.24, 0.48},
		Roughness: 0.4, Metalness: 0.0, Reflectivity: 0.18,
	}

	prims := []Primitive{
		Plane{Height: 0, Mat: floor, Oid: 1},
		Box{Center: Vec3{0, 3.2, -7.4}, Size: Vec3{22, 6.4, 0.4}, Mat: wall, Oid: 2},
		Sphere{Center: Vec3{-2.6, 1.25, -1.6}, Radius: 1.25, Mat: teal, Oid: 3},
		Sphere{Center: Vec3{2.5, 1.35, -1.9}, Radius: 1.35, Mat: coral, Oid: 4},
		Sphere{Center: Vec3{0.1, 0.62, -3.4}, Radius: 0.62, Mat: amber, Oid: 5},
		Box{Center: Vec3{-4.4, 0.85, -2.6}, Size: Vec3{1.5, 1.7, 1.5}, Mat: violet, Oid: 6},
		// Thin occluder: only 0.18 units thick on x, tall and close.
		Box{Center: Vec3{3.9, 1.75, -0.55}, Size: Vec3{0.18, 3.5, 1.1}, Mat: slab, Oid: 7},
	}
	return &Scene{Pris: prims}
}

// FloorObjectID is the stable id of the SSR receiver plane.
const FloorObjectID = 1

// SlabObjectID is the thin foreground occluder used by the thickness test.
const SlabObjectID = 7
