package main

import "math"

// Cascade holds every matrix and metric needed to sample one shadow map.
type Cascade struct {
	Index       int
	SplitNear   float64
	SplitFar    float64
	View        Mat4
	Proj        Mat4
	Vp          Mat4
	TexelWorld  float64 // world units per shadow-map texel (xy)
	DepthWorld  float64 // world units per depth unit
	LightNear   float64
	LightFar    float64
	RadiusWorld float64 // half extent of the square orthographic footprint
	ShadowMap   *ShadowMap
	BlendStart  float64 // camera-space distance where this cascade starts blending out
	PCFRadius   float64 // world-space PCF radius at full strength
}

// practicalSplit blends a uniform and a logarithmic split, the standard CSM scheme.
func practicalSplit(lambda, nearPlane, farPlane float64, i, count int) float64 {
	t := float64(i) / float64(count)
	uniform := nearPlane + (farPlane-nearPlane)*t
	logarithmic := nearPlane * math.Pow(farPlane/nearPlane, t)
	return lambda*logarithmic + (1-lambda)*uniform
}

// lightBasis builds a stable orthonormal frame for the light.
func lightBasis(lightDir Vec3) (right, up, forward Vec3) {
	forward = lightDir.Normalize().Scale(-1) // view-space +z points away from light
	upHint := Vec3{0, 1, 0}
	if math.Abs(forward.Dot(upHint)) > 0.98 {
		upHint = Vec3{0, 0, 1}
	}
	right = upHint.Cross(forward).Normalize()
	up = forward.Cross(right).Normalize()
	return right, up, forward
}

func minMax(vals []float64) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range vals {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return lo, hi
}

// lightDepthRange bounds light-space depth from the receiver sub-frustum plus
// the caster objects (the wide ground plane is intentionally excluded so it
// cannot destroy depth resolution).
func lightDepthRange(lightView Mat4, receiverCorners [8]Vec3, casterBounds AABB, margin float64) (float64, float64) {
	zs := make([]float64, 0, 16)
	for _, c := range receiverCorners {
		zs = append(zs, lightView.transformPoint(c).Z)
	}
	for _, c := range casterBounds.corners() {
		zs = append(zs, lightView.transformPoint(c).Z)
	}
	lo, hi := minMax(zs)
	return lo - margin, hi + margin
}

// BuildCascades performs frustum slicing, light-space fitting and optional
// texel-snap stabilization. stabilized=false reproduces the naive shimmering path.
func BuildCascades(cam Camera, lightDir Vec3, casterBounds AABB, mapSize int, count int, lambda float64, stabilized bool) []*Cascade {
	f, right, up := cam.basis()
	lRight, lUp, lFwd := lightBasis(lightDir)

	cascades := make([]*Cascade, count)
	for i := 0; i < count; i++ {
		n := practicalSplit(lambda, cam.Near, cam.Far, i, count)
		fa := practicalSplit(lambda, cam.Near, cam.Far, i+1, count)
		corners := frustumCorners(cam.Eye, f, up, right, cam.Fovy, cam.Aspect, n, fa)

		// Light-view coordinates of the sub-frustum.
		lp := make([]Vec3, 8)
		xs := make([]float64, 0, 8)
		ys := make([]float64, 0, 8)
		baseView := lookAt(Vec3{}, lFwd.Scale(-1), lUp) // rotation only, eye at origin
		for k, c := range corners {
			lp[k] = baseView.transformPoint(c)
			xs = append(xs, lp[k].X)
			ys = append(ys, lp[k].Y)
		}
		xLo, xHi := minMax(xs)
		yLo, yHi := minMax(ys)

		center := Vec3{(xLo + xHi) / 2, (yLo + yHi) / 2, 0}
		radius := cornersSphereRadius(lp)

		// Square footprint centered on the sub-frustum bounding sphere: its size
		// never changes as the camera rotates, which removes swimming.
		extent := math.Ceil(radius*2*16) / 16
		texel := extent / float64(mapSize)

		// Place the light eye in world space from the (optionally snapped) center.
		viewCenter := center
		if stabilized {
			// Snap the light-space center to the texel grid.
			gx := math.Round(viewCenter.X/texel) * texel
			gy := math.Round(viewCenter.Y/texel) * texel
			viewCenter = Vec3{gx, gy, 0}
		}
		half := extent / 2
		worldCenter := lRight.Scale(viewCenter.X).Add(lUp.Scale(viewCenter.Y))
		// Standard light camera: the eye is on the side the light comes from
		// (-forward) and looks along +forward. Geometry then has positive
		// view-space depth inside a tight measured [near,far] interval.
		originView := lookAt(worldCenter, worldCenter.Add(lFwd), lUp)
		zLo, zHi := lightDepthRange(originView, corners, casterBounds, radius*0.15+1)
		eyeDist := math.Max(-zLo, 0) + 1
		lightEye := worldCenter.Sub(lFwd.Scale(eyeDist))
		view := lookAt(lightEye, lightEye.Add(lFwd), lUp)

		lNear := 0.05
		lFar := lNear + (zHi - zLo) + 1.0
		lFar = math.Max(lFar, lNear+1)
		proj := ortho(viewCenter.X-half, viewCenter.X+half,
			viewCenter.Y-half, viewCenter.Y+half, lNear, lFar)

		// Depth-relative blend band: last 18% of each cascade overlaps the next.
		blendStart := lerp(n, fa, 0.82)

		c := &Cascade{
			Index:       i,
			SplitNear:   n,
			SplitFar:    fa,
			View:        view,
			Proj:        proj,
			Vp:          mul(proj, view),
			TexelWorld:  texel,
			DepthWorld:  lFar - lNear,
			LightNear:   lNear,
			LightFar:    lFar,
			RadiusWorld: half,
			BlendStart:  blendStart,
			// World-space softness grows per cascade but is interpolated at
			// boundaries, so edges never jump from hard to soft. A low sun
			// needs a wide kernel for the long grazing-edge penumbra, and the
			// radius spans several texels so PCF crosses quantization steps.
			PCFRadius: texel * (4.0 + float64(i)*2.5),
		}
		cascades[i] = c
	}
	return cascades
}

// cornersSphereRadius returns the radius of the smallest origin-independent
// bounding sphere for a set of points (mean center + max distance).
func cornersSphereRadius(points []Vec3) float64 {
	var mean Vec3
	for _, p := range points {
		mean = mean.Add(p)
	}
	mean = mean.Scale(1 / float64(len(points)))
	r := 0.0
	for _, p := range points {
		if d := p.Sub(mean).Len(); d > r {
			r = d
		}
	}
	return r
}

// normalBias converts a small world-space depth safety margin into normalized
// light depth units. It complements the receiver normal offset.
func (c *Cascade) normalBias() float64 {
	return c.TexelWorld * 1.2 / c.DepthWorld
}
