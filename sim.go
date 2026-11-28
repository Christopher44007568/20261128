package main

import "math"

// FrameMetrics holds the per-frame numbers written to CSV.
type FrameMetrics struct {
	Frame, Gen                                      int
	NaiveFlicker, NaiveRefError, NaiveFallbackPx    int
	NaiveResident, NaiveLoading                     int
	CachedFlicker, CachedRefError, CachedFallbackPx int
	CachedResident, CachedLoading                   int
	SwitchFlicker                                   int
}

type Scenario struct {
	Name     string
	Path     func(int) Camera
	Switches []LightSwitch
}

type LightSwitch struct {
	Frame            int
	Angle, Elevation float64
}

// FrameSnap stores everything the renderers need for one frame.
type FrameSnap struct {
	Frame, Gen int
	Cam        Camera
	RefGrid    []float64
	NaiveGrid  []float64
	CachedGrid []float64
	NaiveSnap  map[PageID]PageState
	CachedSnap map[PageID]PageState
}

// Result is the full output of one scenario simulation.
type Result struct {
	Scenario       string
	Frames         int
	Metrics        []FrameMetrics
	Snaps          []FrameSnap
	NaiveCounters  *Counters
	CachedCounters *Counters
	World          *World
	ScenarioDef    Scenario
}

const sampleStep = 2

// Run drives both residency strategies over the walkthrough and collects
// per-frame metrics plus full state snapshots for the diagrams.
func Run(scenario Scenario, w *World) *Result {
	naive := NewNaive(w)
	cached := NewCached(w)
	gridN := viewPx / sampleStep

	res := &Result{
		Scenario:    scenario.Name,
		Frames:      frameCount,
		Snaps:       make([]FrameSnap, frameCount),
		World:       w,
		ScenarioDef: scenario,
	}

	var prevNaive []float64

	for f := 0; f < frameCount; f++ {
		for _, sw := range scenario.Switches {
			if sw.Frame == f {
				w.SwitchLight(sw.Angle, sw.Elevation)
			}
		}
		cam := scenario.Path(f)
		naive.Update(cam, f)
		cached.Update(cam, f)

		ref := make([]float64, gridN*gridN)
		naiveShade := make([]float64, gridN*gridN)
		cachedShade := make([]float64, gridN*gridN)
		nCtr, cCtr := naive.Counters(), cached.Counters()

		var nFlicker, cFlicker, nErr, cErr, nFB, cFB int
		for j := 0; j < gridN; j++ {
			for i := 0; i < gridN; i++ {
				wx := cam.X - viewPx/2 + (float64(i)+0.5)*sampleStep
				wy := cam.Y - viewPx/2 + (float64(j)+0.5)*sampleStep
				idx := j*gridN + i
				ref[idx] = w.analyticShadow(wx, wy)

				ns, nl, nst := naive.Resolve(cam, wx, wy, float64(f))
				cs, cl, cst := cached.Resolve(cam, wx, wy, float64(f))
				naiveShade[idx], cachedShade[idx] = ns, cs
				ideal := idealLevel(cam, wx, wy)

				if nst == StateLowModel {
					nCtr.LowModelSamples++
				} else if nl > ideal {
					nCtr.FallbackByLevel[nl]++
				}
				if cst == StateLowModel {
					cCtr.LowModelSamples++
				} else if cl > ideal {
					cCtr.FallbackByLevel[cl]++
				}

				if nst == StateCoarseFallback || nst == StateLowModel {
					nFB++
				}
				if cst == StateCoarseFallback || cst == StateLowModel {
					cFB++
				}
				dn := math.Abs(ns - ref[idx])
				dc := math.Abs(cs - ref[idx])
				nErr += int(dn*dn*1000 + 0.5)
				cErr += int(dc*dc*1000 + 0.5)

				// Paging flicker is the count of viewport pixels whose rendered
				// shadow diverges from the ground truth beyond a threshold.
				// Motion the reference also exhibits is not an error, so this
				// measures residency artifacts (missing pages, coarse fallback,
				// low-model blur) rather than walkthrough movement.
				if !isSwitchFrame(scenario, f) {
					if math.Abs(ns-ref[idx]) > 0.25 {
						nFlicker++
					}
					if math.Abs(cs-ref[idx]) > 0.25 {
						cFlicker++
					}
				}
			}
		}

		// A light switch legitimately changes every silhouette. It is counted
		// separately so strategy flicker stays comparable across scenarios.
		switchFlicker := 0
		if isSwitchFrame(scenario, f) && prevNaive != nil {
			for idx := range ref {
				if math.Abs(naiveShade[idx]-prevNaive[idx]) > 0.15 {
					switchFlicker++
				}
			}
		}

		res.Metrics = append(res.Metrics, FrameMetrics{
			Frame: f, Gen: w.Light.Gen,
			NaiveFlicker:  nFlicker * sampleStep * sampleStep,
			NaiveRefError: nErr, NaiveFallbackPx: nFB * sampleStep * sampleStep,
			NaiveResident: naive.ResidentCount(), NaiveLoading: naive.LoadingCount(),
			CachedFlicker:  cFlicker * sampleStep * sampleStep,
			CachedRefError: cErr, CachedFallbackPx: cFB * sampleStep * sampleStep,
			CachedResident: cached.ResidentCount(), CachedLoading: cached.LoadingCount(),
			SwitchFlicker: switchFlicker * sampleStep * sampleStep,
		})

		res.Snaps[f] = FrameSnap{
			Frame: f, Gen: w.Light.Gen, Cam: cam,
			RefGrid: ref, NaiveGrid: naiveShade, CachedGrid: cachedShade,
			NaiveSnap: naive.Snapshot(), CachedSnap: cached.Snapshot(),
		}
		prevNaive = naiveShade
	}

	res.NaiveCounters = naive.Counters()
	res.CachedCounters = cached.Counters()
	return res
}

func isSwitchFrame(s Scenario, f int) bool {
	for _, sw := range s.Switches {
		if sw.Frame == f {
			return true
		}
	}
	return false
}
