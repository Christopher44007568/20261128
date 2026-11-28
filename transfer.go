package main

import "math"

// TFSample is the result of evaluating the transfer function: an extinction
// coefficient sigma (per unit object-space length) and an emission color C
// (radiance emitted by a fully opaque voxel of this material).
type TFSample struct {
	Sigma float64
	Color Vec3
}

var (
	smokeColor = Vec3{0.62, 0.72, 0.82} // cool, desaturated haze
	coreColor  = Vec3{1.00, 0.42, 0.16} // warm, saturated structures
)

// TwoLayerTF maps scalar density into two overlapping material layers:
// a wide low-density smoke band and a narrow high-density structure band.
// The two opacity ramps overlap around density 0.35 so mixed voxels blend
// both colors instead of being forced through one global slider.
type TwoLayerTF struct{}

func (TwoLayerTF) Eval(density float64) TFSample {
	// Layer 1: smoke, responsive to faint, broad regions.
	wSmoke := Smoothstep(0.04, 0.30, density) * (1 - Smoothstep(0.40, 0.60, density))
	// Layer 2: internal structures, responsive only to dense regions.
	wCore := Smoothstep(0.32, 0.55, density)
	sum := wSmoke + wCore
	if sum == 0 {
		return TFSample{}
	}

	// Extinction stays finite even at full weight, and stays piecewise
	// continuous across the whole density range.
	sigma := 2.4*wSmoke + 15.0*wCore
	color := smokeColor.Scale(wSmoke).Add(coreColor.Scale(wCore)).Scale(1 / sum)
	return TFSample{Sigma: sigma, Color: color}
}

// Ray is an origin plus a unit-length direction in object space.
type Ray struct {
	Orig, Dir Vec3
}

// IntersectUnitCube returns (tNear, tFar, hit) for a ray against [0,1]^3
// using the standard slab test.
func (r Ray) IntersectUnitCube() (float64, float64, bool) {
	tNear, tFar := math.Inf(-1), math.Inf(1)
	for a := 0; a < 3; a++ {
		var o, d float64
		switch a {
		case 0:
			o, d = r.Orig.X, r.Dir.X
		case 1:
			o, d = r.Orig.Y, r.Dir.Y
		default:
			o, d = r.Orig.Z, r.Dir.Z
		}
		if math.Abs(d) < 1e-12 {
			if o < 0 || o > 1 {
				return 0, 0, false
			}
			continue
		}
		t1, t2 := (0-o)/d, (1-o)/d
		if t1 > t2 {
			t1, t2 = t2, t1
		}
		if t1 > tNear {
			tNear = t1
		}
		if t2 < tFar {
			tFar = t2
		}
		if tNear > tFar {
			return 0, 0, false
		}
	}
	if tFar < 0 {
		return 0, 0, false
	}
	if tNear < 0 {
		tNear = 0
	}
	return tNear, tFar, true
}

// Camera is an orthographic camera looking along camera-space -Z.
// Rotation tilts the unit cube; object/camera share the same origin.
type Camera struct {
	Rot       Mat3
	ViewWidth float64 // visible object-space width at the image plane
}

func NewCamera() Camera {
	rot := RotY(-0.55).Mul2(RotX(-0.32))
	return Camera{Rot: rot, ViewWidth: 1.7}
}

// Mul2 chains two rotations: receiver first, then b.
func (m Mat3) Mul2(b Mat3) Mat3 {
	var out Mat3
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			out.M[r][c] = m.M[r][0]*b.M[0][c] + m.M[r][1]*b.M[1][c] + m.M[r][2]*b.M[2][c]
		}
	}
	return out
}

// RayAt builds the object-space ray for normalized image coordinates
// u, v in [-1, 1] (v positive upward).
func (cam Camera) RayAt(u, v float64) Ray {
	half := cam.ViewWidth / 2
	camOrigin := Vec3{u * half, v * half, 5}
	camDir := Vec3{0, 0, -1}
	inv := cam.Rot.T()
	// The unit cube is centered at (0.5,0.5,0.5): rotate about that center
	// by translating back after applying the inverse rotation.
	center := Vec3{0.5, 0.5, 0.5}
	orig := center.Add(inv.Mul(camOrigin))
	return Ray{Orig: orig, Dir: inv.Mul(camDir).Normalize()}
}
