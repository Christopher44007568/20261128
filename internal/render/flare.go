package render

import (
	"math"

	"lensflare/internal/scene"
	"lensflare/internal/vec"
)

// FlareConfig controls threshold detection, ghost layout and occlusion.
type FlareConfig struct {
	// Threshold is the luminance (linear HDR) above which pixels count as
	// flare-driving highlights.
	Threshold float64
	// SampleRadius is the disk radius (in pixels) used for visibility tests.
	SampleRadius int
	// SmoothFrames is the temporal smoothing window for occlusion fade.
	SmoothFrames float64
	// GhostStrength scales additive flare energy.
	GhostStrength float64
}

func DefaultFlareConfig() FlareConfig {
	return FlareConfig{
		Threshold:     1.5,
		SampleRadius:  9,
		SmoothFrames:  5,
		GhostStrength: 1.0,
	}
}

// FlareState carries temporal data across consecutive frames.
type FlareState struct {
	hasPrev    bool
	visibility float64
	intensity  float64
}

// LightSample describes the detected light source in screen space.
type LightSample struct {
	X, Y       float64
	OnScreen   bool
	Intensity  float64
	Visibility float64
}

// ghost is one aperture artifact positioned along the light/center axis.
type ghost struct {
	// T is the axis position: 0 at the light, 1 at the mirrored point.
	T      float64
	Radius float64
	Energy float64
	Tint   vec.V3
	Soft   float64
}

func buildGhosts() []ghost {
	return []ghost{
		{T: 0.2, Radius: 30, Energy: 1.1, Tint: vec.New(1.0, 0.82, 0.6), Soft: 0.32},
		{T: 0.45, Radius: 16, Energy: 0.9, Tint: vec.New(0.65, 0.82, 1.0), Soft: 0.28},
		{T: 0.72, Radius: 40, Energy: 1.05, Tint: vec.New(1.0, 0.72, 0.78), Soft: 0.42},
		{T: 1.0, Radius: 20, Energy: 0.85, Tint: vec.New(0.78, 1.0, 0.88), Soft: 0.3},
		{T: 1.3, Radius: 56, Energy: 1.0, Tint: vec.New(0.7, 0.78, 1.0), Soft: 0.52},
		{T: 1.65, Radius: 12, Energy: 0.7, Tint: vec.New(1.0, 0.94, 0.78), Soft: 0.24},
	}
}

// ProjectLight projects the lamp center into pixel coordinates and returns its
// scene depth (ray t) at that pixel.
func ProjectLight(s *scene.Scene, f *Frame, cam *Camera) (x, y, depth float64, on bool) {
	dir := s.LightPos.Sub(cam.origin).Normalize()
	cx := float64(f.W) / 2.0
	cy := float64(f.H) / 2.0
	aspect := float64(f.W) / float64(f.H)
	tanH := math.Tan(s.FOV / 2)
	bx := dir.Dot(cam.right) / dir.Dot(cam.forward)
	by := dir.Dot(cam.up) / dir.Dot(cam.forward)
	px := cx + bx/(tanH*aspect)*cx
	py := cy - by/(tanH)*cy
	// Depth of the sphere's front surface along this ray, not its center:
	// the depth buffer stores ray parameters to hit points.
	depth = cam.origin.Sub(s.LightPos).Len() - s.LampRadius()
	return px, py, depth, px >= 0 && px < float64(f.W) && py >= 0 && py < float64(f.H)
}

// detectLight finds the brightest threshold-exceeding cluster. If no pixel
// passes the threshold (fully occluded), it falls back to the projected lamp
// position with zero measured intensity.
func detectLight(s *scene.Scene, f *Frame, cam *Camera, cfg FlareConfig) (LightSample, float64) {
	maxLum := 0.0
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			i := f.idx(x, y)
			lum := f.Color[i].Luminance()
			if lum <= cfg.Threshold {
				continue
			}
			if lum > maxLum {
				maxLum = lum
			}
		}
	}

	px, py, lightDepth, on := ProjectLight(s, f, cam)
	// The visibility disk stays anchored at the lamp's geometric projection;
	// the luminance centroid would drift toward the unoccluded sliver while
	// the pillar crosses, corrupting the depth test. The threshold scan
	// above only measures how bright the highlight is.
	intensity := math.Min(1, maxLum/6.0)
	if !on {
		intensity = 0
	}
	return LightSample{X: px, Y: py, OnScreen: on, Intensity: intensity}, lightDepth
}

// measureVisibility samples the depth buffer over a disk around the light.
// A sample is blocked when scene geometry is nearer than the lamp; soft edges
// (silhouette grazing) fade instead of producing a hard on/off switch.
func measureVisibility(f *Frame, ls LightSample, lightDepth float64, radius int) float64 {
	visible := 0.0
	total := 0.0
	r2 := float64(radius * radius)
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			d2 := float64(dx*dx + dy*dy)
			if d2 > r2 {
				continue
			}
			xx := int(math.Round(ls.X)) + dx
			yy := int(math.Round(ls.Y)) + dy
			if xx < 0 || yy < 0 || xx >= f.W || yy >= f.H {
				continue
			}
			// Circular, not square, weighting with a soft rim.
			w := 1 - 0.35*math.Sqrt(d2)/float64(radius)
			total += w
			d := f.Depth[f.idx(xx, yy)]
			if d >= lightDepth-1e-3 {
				visible += w
			}
		}
	}
	if total == 0 {
		return 0
	}
	return visible / total
}
