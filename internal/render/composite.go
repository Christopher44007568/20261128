package render

import (
	"math"

	"lensflare/internal/scene"
	"lensflare/internal/vec"
)

// ApplyFlare is a full post pass driven entirely by the current frame's
// luminance and depth buffers plus temporal state — no static overlay.
func ApplyFlare(s *scene.Scene, f *Frame, cam *Camera, cfg FlareConfig, state *FlareState) LightSample {
	light, lightDepth := detectLight(s, f, cam, cfg)

	vis := 0.0
	if light.OnScreen {
		vis = measureVisibility(f, light, lightDepth, cfg.SampleRadius)
		// Silhouette band: partial coverage yields a gradual ramp.
		vis = vec.Smoothstep(0.08, 0.85, vis)
	}

	if !state.hasPrev {
		state.visibility = vis
		state.intensity = light.Intensity
		state.hasPrev = true
	} else {
		// Asymmetric exponential fade: visibility drops quickly when the
		// occluder covers the lamp (so the flare never lags fully on behind
		// the pillar), but recovers more slowly for a soft reappearance.
		a := 1 / cfg.SmoothFrames
		if vis < state.visibility {
			a = 1 / (cfg.SmoothFrames * 0.3)
		}
		state.visibility += (vis - state.visibility) * a
		state.intensity += (light.Intensity - state.intensity) * a
	}
	light.Visibility = state.visibility

	// Visibility alone drives flare energy. The threshold intensity stays
	// reported for diagnostics but is not multiplied in: an exposed sliver of
	// the lamp still reads as full HDR luminance, which would otherwise make
	// a nearly-occluded flare pop back to full strength.
	drive := state.visibility
	if drive <= 1e-4 {
		return light
	}

	cx := float64(f.W-1) / 2
	cy := float64(f.H-1) / 2
	// Mirror point of the light through the screen center.
	mx := 2*cx - light.X
	my := 2*cy - light.Y

	// Compact bloom around the lamp itself, also occlusion modulated.
	addGlow(f, light.X, light.Y, float64(cfg.SampleRadius)*2.2,
		vec.New(1, 0.92, 0.78).Scale(0.55*drive))

	for _, g := range buildGhosts() {
		gx := light.X + (mx-light.X)*g.T
		gy := light.Y + (my-light.Y)*g.T
		if gx < -g.Radius*2 || gx > float64(f.W)+g.Radius*2 ||
			gy < -g.Radius*2 || gy > float64(f.H)+g.Radius*2 {
			continue
		}
		energy := g.Energy * drive * cfg.GhostStrength
		addGhost(f, gx, gy, g.Radius, g.Tint.Scale(energy), g.Soft)
	}
	return light
}

// addGhost paints a ring+core aperture sprite with a soft falloff.
func addGhost(f *Frame, cx, cy, radius float64, color vec.V3, soft float64) {
	r := int(math.Ceil(radius))
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			xx := int(math.Round(cx)) + dx
			yy := int(math.Round(cy)) + dy
			if xx < 0 || yy < 0 || xx >= f.W || yy >= f.H {
				continue
			}
			d := math.Hypot(float64(dx)+cx-math.Round(cx), float64(dy)+cy-math.Round(cy))
			q := d / radius
			if q > 1 {
				continue
			}
			// Ring peak near q=0.75 plus a soft central core.
			ring := math.Exp(-math.Pow((q-0.75)/(soft+1e-6), 2))
			core := math.Exp(-q * q * 4)
			edge := 1 - vec.Smoothstep(0.85, 1.0, q)
			w := (0.7*ring + 0.6*core) * edge
			i := f.idx(xx, yy)
			f.Color[i] = f.Color[i].Add(color.Scale(w))
		}
	}
}

// addGlow paints a wide Gaussian-like glow.
func addGlow(f *Frame, cx, cy, radius float64, color vec.V3) {
	r := int(math.Ceil(radius))
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			xx := int(math.Round(cx)) + dx
			yy := int(math.Round(cy)) + dy
			if xx < 0 || yy < 0 || xx >= f.W || yy >= f.H {
				continue
			}
			d2 := float64(dx*dx+dy*dy) / (radius * radius)
			if d2 > 1 {
				continue
			}
			w := math.Exp(-d2 * 3.2)
			i := f.idx(xx, yy)
			f.Color[i] = f.Color[i].Add(color.Scale(w))
		}
	}
}
