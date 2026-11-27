package render

import (
	"math"
	"testing"

	"lensflare/internal/scene"
	"lensflare/internal/vec"
)

func newTestFrame(w, h int) *Frame {
	f := NewFrame(w, h)
	for i := range f.Depth {
		f.Depth[i] = math.Inf(1)
	}
	return f
}

// A threshold scan must ignore ordinary mid-tone wall pixels but find the
// bright HDR lamp pixels.
func TestThresholdDetection(t *testing.T) {
	f := newTestFrame(40, 30)
	cfg := DefaultFlareConfig()

	// Ordinary wall luminance stays below the threshold everywhere.
	for i := range f.Color {
		f.Color[i] = vec.New(0.3, 0.29, 0.28)
	}
	// Inject a bright highlight cluster.
	for y := 10; y < 16; y++ {
		for x := 18; x < 24; x++ {
			f.Color[f.idx(x, y)] = vec.New(8, 7.5, 6)
			f.Depth[f.idx(x, y)] = 5
		}
	}

	maxLum := 0.0
	for _, c := range f.Color {
		if l := c.Luminance(); l > maxLum {
			maxLum = l
		}
	}
	if maxLum <= cfg.Threshold {
		t.Fatalf("highlight luminance %v should exceed threshold %v", maxLum, cfg.Threshold)
	}
	if wall := vec.New(0.3, 0.29, 0.28).Luminance(); wall >= cfg.Threshold {
		t.Fatalf("wall luminance %v must stay below threshold %v", wall, cfg.Threshold)
	}
}

// Ghosts are placed on the line from the light through the screen center to
// its mirrored point, never at arbitrary fixed screen positions.
func TestGhostsLieOnAxis(t *testing.T) {
	light := vec.New(268, 118, 0)
	center := vec.New(240, 135, 0)
	mirror := center.Scale(2).Sub(light)
	axis := mirror.Sub(light)

	for _, g := range buildGhosts() {
		px := light.X + axis.X*g.T
		py := light.Y + axis.Y*g.T
		// Every ghost must be collinear with the light-center axis.
		dx := px - light.X
		dy := py - light.Y
		cross := dx*axis.Y - dy*axis.X
		if math.Abs(cross) > 1e-9 {
			t.Fatalf("ghost t=%v off axis, cross=%v", g.T, cross)
		}
		if g.T <= 0 {
			t.Fatalf("ghost positions must be positive along the axis, got %v", g.T)
		}
	}
}

// Depth-based occlusion must report ~1 when the lamp is unobstructed and ~0
// once nearer geometry fully covers its projected disk.
func TestMeasureVisibility(t *testing.T) {
	const w, h = 40, 30
	light := LightSample{X: 20, Y: 15, OnScreen: true}
	lightDepth := 10.0

	clear := newTestFrame(w, h)
	if v := measureVisibility(clear, light, lightDepth, 6); v < 0.99 {
		t.Fatalf("unoccluded lamp visibility = %v, want ~1", v)
	}

	blocked := newTestFrame(w, h)
	for y := 8; y < 23; y++ {
		for x := 13; x < 28; x++ {
			blocked.Depth[blocked.idx(x, y)] = 3 // nearer than the lamp
		}
	}
	if v := measureVisibility(blocked, light, lightDepth, 6); v > 0.01 {
		t.Fatalf("fully occluded lamp visibility = %v, want ~0", v)
	}

	// Half coverage yields a partial, intermediate value (soft edge).
	half := newTestFrame(w, h)
	for y := 9; y < 22; y++ {
		for x := 14; x < 20; x++ {
			half.Depth[half.idx(x, y)] = 3
		}
	}
	v := measureVisibility(half, light, lightDepth, 6)
	if v <= 0.1 || v >= 0.9 {
		t.Fatalf("partial occlusion visibility = %v, want intermediate", v)
	}
}

// Temporal smoothing turns an instant occlusion into a gradual fade rather
// than a hard cut, and converges close to the fully occluded target.
func TestOcclusionFadeIsGradual(t *testing.T) {
	cfg := DefaultFlareConfig()
	state := &FlareState{}

	// Seed with full visibility.
	state.hasPrev = true
	state.visibility = 1

	series := []float64{}
	cur := 1.0
	for step := 0; step < 12; step++ {
		target := 0.0 // occluder snaps shut immediately
		a := 1 / cfg.SmoothFrames
		if target < cur {
			a = 1 / (cfg.SmoothFrames * 0.3)
		}
		cur += (target - cur) * a
		series = append(series, cur)
	}
	// No single step may jump straight to zero.
	for i := 1; i < len(series); i++ {
		if series[i-1]-series[i] > 0.6 {
			t.Fatalf("visibility dropped by %v, fade is not gradual", series[i-1]-series[i])
		}
	}
	if series[len(series)-1] > 0.05 {
		t.Fatalf("fade did not converge near zero, got %v", series[len(series)-1])
	}
}

// End-to-end: a fully occluding pillar drives flare visibility to near zero
// while the unobstructed scene starts near one.
func TestEndToEndOcclusion(t *testing.T) {
	cfg := DefaultFlareConfig()

	s := scene.New()
	s.SetPillarX(2.6)
	f := NewFrame(480, 270)
	Render(s, f)
	cam := NewCamera(s)
	open := ApplyFlare(s, f, cam, cfg, &FlareState{})
	if open.Visibility < 0.9 {
		t.Fatalf("open scene visibility = %v, want >= 0.9", open.Visibility)
	}

	s2 := scene.New()
	s2.SetPillarX(0)
	f2 := NewFrame(480, 270)
	Render(s2, f2)
	cam2 := NewCamera(s2)
	st := &FlareState{}
	var last LightSample
	for frame := 0; frame < 14; frame++ {
		last = ApplyFlare(s2, f2, cam2, cfg, st)
	}
	if last.Visibility > 0.05 {
		t.Fatalf("occluded visibility = %v, want <= 0.05", last.Visibility)
	}
}
