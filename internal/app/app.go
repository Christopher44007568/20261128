package app

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"occlusiondemo/internal/occlusion"
	"occlusiondemo/internal/render"
	"occlusiondemo/internal/scene"
)

type Config struct {
	Width, Height int
	Frames        int
	OutDir        string
	Save          bool
}

func DefaultConfig() Config {
	return Config{Width: 1280, Height: 720, Frames: 4, OutDir: "out", Save: true}
}

type InstanceState struct {
	ID            int
	BornFrame     int
	Bounds        render.ScreenBox
	NearZ         float64
	Projected     bool
	Culled        bool
	HistoryReused bool
	NewlyAppeared bool
	FalseCulled   bool
	VisiblePixels int
	Level         int
	CoveredCells  int
	OccludedCells int
	VerifiedFrame int
}

type Stats struct {
	Candidates         int                  `json:"candidates"`
	BatchTested        int                  `json:"batch_tested"`
	HistoryReused      int                  `json:"history_reused"`
	HistoryProtected   int                  `json:"history_protected_new_objects"`
	Culled             int                  `json:"culled"`
	Passed             int                  `json:"passed"`
	FalseCulled        int                  `json:"false_culled"`
	FalseCulledPixels  int                  `json:"false_culled_pixels"`
	NewlyAppeared      int                  `json:"newly_appeared"`
	Batch              occlusion.BatchStats `json:"batch"`
	RenderMilliseconds int64                `json:"render_ms"`
}

type FrameResult struct {
	Frame          int
	Scene          scene.Scene
	States         []InstanceState
	Stats          Stats
	Final          *render.Image
	Candidates     *render.Image
	PassedImage    *render.Image
	FalseCulledImg *render.Image
}

type RunResult struct {
	Config Config
	Final  FrameResult
	Frames []Stats
}

func Run(cfg Config) (RunResult, error) {
	if cfg.Width < 64 || cfg.Height < 64 {
		return RunResult{}, fmt.Errorf("resolution must be at least 64x64")
	}
	if cfg.Frames < 1 {
		return RunResult{}, fmt.Errorf("frames must be at least 1")
	}
	history := NewHistory(2)
	var final FrameResult
	frameStats := make([]Stats, 0, cfg.Frames)
	for frame := 0; frame < cfg.Frames; frame++ {
		sc := scene.Build(frame, cfg.Width, cfg.Height)
		frameResult := processFrame(sc, history)
		frameStats = append(frameStats, frameResult.Stats)
		history.Commit(historyEntries(frameResult))
		if frame == cfg.Frames-1 {
			final = frameResult
		}
	}
	if cfg.Save {
		if err := saveFrame(cfg.OutDir, final, frameStats, history.MaxAge); err != nil {
			return RunResult{}, err
		}
	}
	return RunResult{Config: cfg, Final: final, Frames: frameStats}, nil
}

func processFrame(sc scene.Scene, history *History) FrameResult {
	start := time.Now()
	cam := sc.Camera
	env := render.NewImage(cam.Width, cam.Height)
	env.Fill(render.Color{R: 24, G: 29, B: 33})
	for _, obj := range sc.Env {
		render.DrawBox(env, cam, obj.Box, obj.Color)
	}
	pyramid := occlusion.BuildPyramid(env.Depth, cam.Width, cam.Height)
	view := viewHash(cam)
	revision := revisionHash(sc.Env)

	states := make([]InstanceState, len(sc.Instances))
	pending := make([]occlusion.Candidate, 0, len(sc.Instances))
	pendingIndex := make([]int, 0, len(sc.Instances))
	stats := Stats{}
	for i, inst := range sc.Instances {
		state := &states[i]
		state.ID, state.BornFrame = inst.ID, inst.BornFrame
		if inst.BornFrame == sc.Frame {
			state.NewlyAppeared = true
			stats.NewlyAppeared++
		}
		bounds, ok := cam.ProjectBox(inst.Box)
		if !ok {
			continue
		}
		state.Projected = true
		state.Bounds, state.NearZ = bounds, bounds.NearZ
		stats.Candidates++
		if rec, reusable := history.CanReuse(inst, bounds, sc.Frame, view, revision); reusable {
			state.Culled = rec.Culled
			state.HistoryReused = true
			state.VerifiedFrame = rec.Frame
			stats.HistoryReused++
		} else {
			if state.NewlyAppeared {
				stats.HistoryProtected++
			}
			pending = append(pending, occlusion.Candidate{ID: inst.ID, Bounds: bounds, NearZ: bounds.NearZ})
			pendingIndex = append(pendingIndex, i)
		}
	}

	const depthBias = 0.08
	batchResults, batchStats := pyramid.CullBatch(pending, depthBias)
	stats.Batch = batchStats
	stats.BatchTested = len(pending)
	for i, cull := range batchResults {
		state := &states[pendingIndex[i]]
		state.Culled = cull.Culled
		state.VerifiedFrame = sc.Frame
		state.Level = cull.Level
		state.CoveredCells = cull.CoveredCells
		state.OccludedCells = cull.OccludedCells
	}

	for i := range states {
		state := &states[i]
		if !state.Projected {
			continue
		}
		if state.Culled {
			stats.Culled++
		} else {
			stats.Passed++
		}
		if state.Culled {
			state.VisiblePixels = render.BoxVisiblePixels(env, cam, sc.Instances[i].Box)
			if state.VisiblePixels > 0 {
				state.FalseCulled = true
				stats.FalseCulled++
				stats.FalseCulledPixels += state.VisiblePixels
			}
		}
	}

	final := env.Clone()
	for _, inst := range sc.Instances {
		render.DrawBox(final, cam, inst.Box, inst.Color)
	}
	stats.RenderMilliseconds = time.Since(start).Milliseconds()
	return FrameResult{
		Frame: sc.Frame, Scene: sc, States: states, Stats: stats, Final: final,
		Candidates:     debugFrame(final, states, candidateSelector, render.Color{R: 244, G: 167, B: 55}, 1),
		PassedImage:    debugFrame(final, states, passedSelector, render.Color{R: 65, G: 225, B: 126}, 2),
		FalseCulledImg: debugFrame(final, states, falseCulledSelector, render.Color{R: 255, G: 63, B: 72}, 3),
	}
}

func historyEntries(result FrameResult) map[int]historyRecord {
	view := viewHash(result.Scene.Camera)
	revision := revisionHash(result.Scene.Env)
	out := make(map[int]historyRecord, len(result.States))
	for _, state := range result.States {
		if !state.Projected {
			continue
		}
		out[state.ID] = historyRecord{
			Frame: state.VerifiedFrame, Culled: state.Culled,
			Bounds: state.Bounds, NearZ: state.NearZ,
			View: view, Revision: revision,
		}
	}
	return out
}

func debugFrame(base *render.Image, states []InstanceState, selectFn func(InstanceState) bool, color render.Color, thickness int) *render.Image {
	img := base.Clone()
	img.Dim(0.38)
	for _, state := range states {
		if state.Projected && selectFn(state) {
			img.DrawRect(state.Bounds, color, thickness)
		}
	}
	return img
}

func candidateSelector(state InstanceState) bool { return state.Projected }
func passedSelector(state InstanceState) bool    { return state.Projected && !state.Culled }
func falseCulledSelector(state InstanceState) bool {
	return state.Projected && state.FalseCulled
}

func saveFrame(outDir string, result FrameResult, frames []Stats, maxHistoryAge int) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	images := []struct {
		name  string
		image *render.Image
	}{
		{"final.png", result.Final},
		{"candidates.png", result.Candidates},
		{"passed.png", result.PassedImage},
		{"false_culled.png", result.FalseCulledImg},
	}
	for _, item := range images {
		if err := writePNG(filepath.Join(outDir, item.name), item.image); err != nil {
			return err
		}
	}
	metrics := struct {
		Final         Stats   `json:"final"`
		Frames        []Stats `json:"frames"`
		HistoryMaxAge int     `json:"history_max_age"`
		HistoryNote   string  `json:"history_note"`
	}{
		Final: result.Stats, Frames: frames, HistoryMaxAge: maxHistoryAge,
		HistoryNote: "history entries are reused for at most MaxAge verified frames; newly born IDs always bypass history",
	}
	return writeJSON(filepath.Join(outDir, "metrics.json"), metrics)
}
