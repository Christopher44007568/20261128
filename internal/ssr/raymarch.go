package ssr

import "math"

// MarchConfig holds the screen-space ray-marching parameters.
type MarchConfig struct {
	MaxSteps         int
	Thickness        float64 // view-space thickness tolerance
	MaxRayDistance   float64 // view-space travel budget
	EdgeFadePixels   float64
	DistanceFadeFrom float64
	DistanceFadeTo   float64
	RefineIterations int
}

func DefaultMarchConfig() MarchConfig {
	return MarchConfig{
		MaxSteps:         96,
		Thickness:        0.28,
		MaxRayDistance:   16.0,
		EdgeFadePixels:   24.0,
		DistanceFadeFrom: 1.2,
		DistanceFadeTo:   11.0,
		RefineIterations: 6,
	}
}

// Fallback reasons recorded per reflective pixel. The mask view exposes them.
const (
	FallbackNone       = 0 // SSR hit accepted
	FallbackOffScreen  = 1 // ray left the screen bounds
	FallbackThickness  = 2 // surface gap exceeded the thickness tolerance
	FallbackMaxSteps   = 3 // travel budget exhausted without a hit
	FallbackBehindCam  = 4 // projected behind the near plane
	FallbackNonReflect = 5 // pixel was not reflective enough to run SSR
)

// MarchResult is the per-pixel output of the screen-space pass.
type MarchResult struct {
	Hit          bool
	GuardReject  bool // thickness guard fired (anti-attraction evidence)
	Reason       int
	HitU, HitQ   float64
	Travel       float64
	Gap          float64 // depth gap at accepted hit, drives thickness confidence
	ConfEdge     float64
	ConfDistance float64
	ConfAngle    float64
	ConfThick    float64
	Confidence   float64
	Steps        int
}

type depthSample struct {
	depth float64
	ok    bool
	oid   int
}

func (g *GBuffer) sampleDepth(u, q float64, selfID int) depthSample {
	ix, iy := int(math.Floor(u)), int(math.Floor(q))
	if ix < 0 || iy < 0 || ix >= g.W || iy >= g.H {
		return depthSample{}
	}
	i := iy*g.W + ix
	if !g.Hit[i] {
		return depthSample{}
	}
	return depthSample{depth: g.Depth[i], ok: true, oid: g.ObjID[i]}
}

// hash01 is a deterministic per-pixel jitter in [0,1).
func hash01(x, y, frame int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(frame)*1442695041 + 1274126177
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(1<<24)
}

// March runs one screen-space reflection ray for pixel (x,y).
//
// For every step the ray point is projected into the G-buffer. A hit is only
// accepted when the ray crosses a stored surface (gap changes sign) and the
// crossing gap fits within cfg.Thickness after binary refinement. A crossing
// whose gap is larger than the thickness tolerance is rejected and reported as
// FallbackThickness, which prevents the ray from snapping onto unrelated
// foreground geometry.
func March(g *GBuffer, cam *Camera, x, y, frame int, roughness float64, cfg MarchConfig) MarchResult {
	i := y*g.W + x
	res := MarchResult{Reason: FallbackMaxSteps}
	if !g.Hit[i] {
		res.Reason = FallbackNonReflect
		return res
	}

	origin := Vec3{g.ViewX[i], g.ViewY[i], g.ViewZ[i]}
	viewRay := origin.Norm()
	n := g.Normal[i]
	reflectDir := Reflect(viewRay, n).Norm()

	if roughness > 0.01 {
		seedA := hash01(x, y, frame) * math.Pi * 2
		seedB := hash01(x+17, y-31, frame+7)
		tangent := Vec3{1, 0, 0}
		if math.Abs(n.X) > 0.9 {
			tangent = Vec3{0, 1, 0}
		}
		tangent = tangent.Sub(n.Scale(tangent.Dot(n))).Norm()
		bitangent := n.Cross(tangent).Norm()
		amount := roughness * 0.35
		jitter := tangent.Scale(math.Cos(seedA) * seedB * amount).
			Add(bitangent.Scale(math.Sin(seedA) * seedB * amount))
		reflectDir = reflectDir.Add(jitter).Norm()
	}

	res.ConfAngle = Clamp01(1 - math.Abs(reflectDir.Dot(n))*0.55)

	stepLen := cfg.MaxRayDistance / float64(cfg.MaxSteps)
	jitter := hash01(x*3+1, y*5-2, frame)
	dist := stepLen * (0.35 + 0.65*jitter)
	selfID := g.ObjID[i]

	prevPos := origin
	prevGap := 0.0
	prevValid := false

	for step := 0; step < cfg.MaxSteps; step++ {
		res.Steps = step + 1
		pos := origin.Add(reflectDir.Scale(dist))
		res.Travel = dist

		u, q, projOK := cam.Project(pos, g.W, g.H)
		if !projOK {
			res.Reason = FallbackBehindCam
			return res
		}
		if u < 0 || q < 0 || u >= float64(g.W) || q >= float64(g.H) {
			res.Reason = FallbackOffScreen
			return res
		}

		s := g.sampleDepth(u, q, selfID)
		if !s.ok || s.oid == selfID {
			prevValid = false
			dist += stepLen
			if dist > cfg.MaxRayDistance {
				break
			}
			continue
		}

		gap := s.depth - pos.Z // >0: ray still in front of the stored surface
		if prevValid && prevGap >= 0 && gap < 0 {
			// Surface crossing between prevPos and pos.
			hitU, hitQ, hitGap, accepted := refine(g, cam, prevPos, pos, selfID, cfg)
			if !accepted {
				res.Reason = FallbackThickness
				res.GuardReject = true
				return res
			}
			fillHit(&res, g, hitU, hitQ, hitGap, dist, cfg)
			return res
		}
		if gap >= 0 && gap <= cfg.Thickness {
			// Ray point already sits inside the surface thickness shell.
			fillHit(&res, g, u, q, gap, dist, cfg)
			return res
		}

		prevPos, prevGap, prevValid = pos, gap, true
		dist += stepLen
		if dist > cfg.MaxRayDistance {
			break
		}
	}
	return res
}

func fillHit(res *MarchResult, g *GBuffer, u, q, gap, dist float64, cfg MarchConfig) {
	res.Hit = true
	res.GuardReject = false
	res.Reason = FallbackNone
	res.HitU, res.HitQ = u, q
	res.Gap = gap
	res.ConfEdge = edgeConfidence(g, u, q, cfg.EdgeFadePixels)
	res.ConfDistance = 1 - Smoothstep(cfg.DistanceFadeFrom, cfg.DistanceFadeTo, dist)
	res.ConfThick = 1 - Smoothstep(cfg.Thickness*0.35, cfg.Thickness, gap)
	res.Confidence = Clamp01(res.ConfEdge * res.ConfDistance * res.ConfAngle * res.ConfThick)
}

// refine binary-searches the crossing between lo (in front of the surface)
// and hi (behind it) and accepts only if the final gap fits the thickness.
func refine(g *GBuffer, cam *Camera, lo, hi Vec3, selfID int, cfg MarchConfig) (u, q, gap float64, ok bool) {
	a, b := lo, hi
	for k := 0; k < cfg.RefineIterations; k++ {
		mid := a.Lerp(b, 0.5)
		mu, mq, projOK := cam.Project(mid, g.W, g.H)
		if !projOK || mu < 0 || mq < 0 || mu >= float64(g.W) || mq >= float64(g.H) {
			return 0, 0, 0, false
		}
		s := g.sampleDepth(mu, mq, selfID)
		if !s.ok || s.oid == selfID {
			a = mid
			continue
		}
		if mid.Z <= s.depth {
			a = mid // still in front
		} else {
			b = mid // behind
		}
	}
	u, q, ok = cam.Project(a, g.W, g.H)
	if !ok {
		return 0, 0, 0, false
	}
	s := g.sampleDepth(u, q, selfID)
	if !ok || s.oid == selfID {
		return 0, 0, 0, false
	}
	gap = s.depth - a.Z
	if gap < 0 || gap > cfg.Thickness {
		return 0, 0, 0, false
	}
	return u, q, gap, true
}

func edgeConfidence(g *GBuffer, u, q, fade float64) float64 {
	d := math.Min(math.Min(u, float64(g.W)-1-u), math.Min(q, float64(g.H)-1-q))
	return Smoothstep(0, fade, d)
}
