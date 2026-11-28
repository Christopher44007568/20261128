package occlusion

import (
	"math"

	"occlusiondemo/internal/render"
)

type Level struct {
	Width, Height int
	Shift         int
	Data          []float32
}

type Pyramid struct {
	Levels []Level
}

func BuildPyramid(depth []float32, width, height int) *Pyramid {
	base := append([]float32(nil), depth...)
	p := &Pyramid{Levels: []Level{{Width: width, Height: height, Data: base}}}
	for len(p.Levels) < 32 {
		prev := &p.Levels[len(p.Levels)-1]
		if prev.Width == 1 && prev.Height == 1 {
			break
		}
		nextW := (prev.Width + 1) / 2
		nextH := (prev.Height + 1) / 2
		level := Level{
			Width: nextW, Height: nextH, Shift: len(p.Levels),
			Data: make([]float32, nextW*nextH),
		}
		for y := 0; y < nextH; y++ {
			for x := 0; x < nextW; x++ {
				v := float32(math.Inf(-1))
				for dy := 0; dy < 2; dy++ {
					for dx := 0; dx < 2; dx++ {
						px, py := x*2+dx, y*2+dy
						if px >= prev.Width || py >= prev.Height {
							continue
						}
						v = max(v, prev.Data[py*prev.Width+px])
					}
				}
				level.Data[y*nextW+x] = v
			}
		}
		p.Levels = append(p.Levels, level)
	}
	return p
}

type Candidate struct {
	ID     int
	Bounds render.ScreenBox
	NearZ  float64
}

type CullResult struct {
	Culled        bool
	Level         int
	CoveredCells  int
	OccludedCells int
}

type BatchStats struct {
	Candidates          int   `json:"candidates"`
	Tested              int   `json:"tested"`
	Culled              int   `json:"culled"`
	TileSamples         int   `json:"tile_samples"`
	CellChecks          int   `json:"cell_checks"`
	PixelChecks         int   `json:"naive_pixel_checks"`
	ConservativePadding int   `json:"conservative_padding_px"`
	LevelHistogram      []int `json:"level_histogram"`
}

type tileKey struct {
	Level uint8
	X, Y  int
}

func chooseLevel(bounds render.ScreenBox, maxLevel, maxCells int) int {
	level := 0
	for level < maxLevel {
		step := 1 << level
		cellsX := (bounds.Width() + step - 1) / step
		cellsY := (bounds.Height() + step - 1) / step
		if cellsX <= maxCells && cellsY <= maxCells {
			break
		}
		level++
	}
	return level
}

func (p *Pyramid) CullBatch(candidates []Candidate, bias float64) ([]CullResult, BatchStats) {
	results := make([]CullResult, len(candidates))
	stats := BatchStats{
		Candidates:          len(candidates),
		Tested:              len(candidates),
		ConservativePadding: 2,
		LevelHistogram:      make([]int, len(p.Levels)),
	}
	if len(candidates) == 0 {
		return results, stats
	}

	maxCells := 8
	maxLevel := min(len(p.Levels)-1, 7)
	base := p.Levels[0]
	keyedCells := make([]cellRange, len(candidates))
	occludedCells := make([]int, len(candidates))
	bins := make(map[tileKey][]int)

	for i, cand := range candidates {
		bounds := expandBounds(cand.Bounds, 2, base.Width, base.Height)
		level := chooseLevel(bounds, maxLevel, maxCells)
		keyedCells[i] = cellRangeFor(bounds, level)
		results[i].Level = level
		results[i].CoveredCells = keyedCells[i].count()
		stats.PixelChecks += bounds.Width() * bounds.Height()
		stats.LevelHistogram[level]++
		cr := keyedCells[i]
		for y := cr.Y0; y <= cr.Y1; y++ {
			for x := cr.X0; x <= cr.X1; x++ {
				key := tileKey{Level: uint8(level), X: x, Y: y}
				bins[key] = append(bins[key], i)
			}
		}
	}

	for key, ids := range bins {
		level := p.Levels[key.Level]
		value := level.Data[key.Y*level.Width+key.X]
		stats.TileSamples++
		for _, id := range ids {
			stats.CellChecks++
			if float64(value)+bias < candidates[id].NearZ {
				occludedCells[id]++
			}
		}
	}

	for i := range candidates {
		results[i].OccludedCells = occludedCells[i]
		results[i].Culled = results[i].CoveredCells > 0 &&
			occludedCells[i] == results[i].CoveredCells
		if results[i].Culled {
			stats.Culled++
		}
	}
	return results, stats
}

func expandBounds(bounds render.ScreenBox, padding, width, height int) render.ScreenBox {
	bounds.MinX = max(0, bounds.MinX-padding)
	bounds.MinY = max(0, bounds.MinY-padding)
	bounds.MaxX = min(width-1, bounds.MaxX+padding)
	bounds.MaxY = min(height-1, bounds.MaxY+padding)
	return bounds
}

type cellRange struct {
	X0, Y0, X1, Y1 int
}

func cellRangeFor(bounds render.ScreenBox, level int) cellRange {
	shift := uint(level)
	return cellRange{
		X0: bounds.MinX >> shift,
		Y0: bounds.MinY >> shift,
		X1: bounds.MaxX >> shift,
		Y1: bounds.MaxY >> shift,
	}
}

func (r cellRange) count() int {
	if r.X1 < r.X0 || r.Y1 < r.Y0 {
		return 0
	}
	return (r.X1 - r.X0 + 1) * (r.Y1 - r.Y0 + 1)
}
