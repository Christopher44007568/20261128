// Package scatter distributes vegetation instances over a terrain using
// slope/height/road/water/density weights, with deterministic per-chunk
// caching so edits (e.g. moving a road) only recompute affected chunks.
package scatter

import (
	"math"
	"math/rand/v2"

	"vegscatter/internal/road"
	"vegscatter/internal/terrain"
)

// Species identifies a vegetation model.
type Species int

const (
	Shrub Species = iota
	Oak
	Pine
)

// Instance is one placed vegetation model.
type Instance struct {
	X, Y    float64
	GroundY float64 // terrain height the roots are sunk to
	Species Species
	Scale   float64
	// FloatingRoot marks instances whose root disc straddles a height
	// step larger than the tolerance (roots would hang in the air).
	FloatingRoot bool
	RootDelta    float64
}

// Params controls weighting and placement.
type Params struct {
	ChunkSize   float64 // world units per scatter chunk
	CellSize    float64 // jittered-grid cell inside a chunk
	BaseDensity float64 // expected accept probability at weight 1
	MaxSlope    float64 // slope where density hits 0 (rise/run)
	TreeLine    float64 // height above which nothing grows
	WaterFade   float64 // height band above water level with no growth
	RootRadius  float64 // radius of the root disc sample ring
	RootTol     float64 // max allowed height span across the root disc
}

// DefaultParams returns a workable parameter set.
func DefaultParams() Params {
	return Params{
		ChunkSize:   64,
		CellSize:    5,
		BaseDensity: 0.85,
		MaxSlope:    0.55,
		TreeLine:    34,
		WaterFade:   1.2,
		RootRadius:  1.6,
		RootTol:     1.4,
	}
}

// Scatterer owns the terrain, road and the per-chunk instance cache.
type Scatterer struct {
	Ter    *terrain.Terrain
	Road   *road.Road
	Params Params
	Seed   int64

	cache       map[[2]int][]Instance
	Recomputed  int // chunks recomputed during the last Ensure
	CacheHits   int // chunks served from cache during the last Ensure
}

// New creates a scatterer.
func New(seed int64, ter *terrain.Terrain, rd *road.Road, p Params) *Scatterer {
	return &Scatterer{Ter: ter, Road: rd, Params: p, Seed: seed, cache: make(map[[2]int][]Instance)}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smoothstep(edge0, edge1, v float64) float64 {
	if edge0 == edge1 {
		if v < edge0 {
			return 0
		}
		return 1
	}
	t := clamp01((v - edge0) / (edge1 - edge0))
	return t * t * (3 - 2*t)
}

// Weight returns the vegetation density weight in [0,1] at (x, y).
// It combines water, height band, slope, road clearance and a noise
// density mask so slopes stay evenly covered instead of showing gaps.
func (s *Scatterer) Weight(x, y float64) float64 {
	h := s.Ter.Height(x, y)
	// hard water mask with a small dry-off band above the shoreline
	if h < s.Ter.WaterLevel+s.Params.WaterFade {
		return 0
	}
	// height band: fade in above the shore, fade out at the tree line
	wl := s.Ter.WaterLevel + s.Params.WaterFade
	hf := smoothstep(wl, wl+4, h) * (1 - smoothstep(s.Params.TreeLine-4, s.Params.TreeLine, h))
	// slope: full density on gentle ground, fading to zero at MaxSlope
	sf := 1 - smoothstep(s.Params.MaxSlope*0.6, s.Params.MaxSlope, s.Ter.Slope(x, y))
	// road clearance
	rf := s.Road.Factor(x, y)
	// patchiness mask keeps the distribution natural
	nf := 0.55 + 0.45*s.Ter.Noise01(x, y, 0.02)
	return clamp01(hf * sf * rf * nf)
}

// pickSpecies chooses a model by elevation band.
func (s *Scatterer) pickSpecies(h float64, r *rand.Rand) Species {
	switch {
	case h > s.Params.TreeLine-8:
		return Pine
	case h < s.Ter.WaterLevel+6:
		if r.Float64() < 0.6 {
			return Shrub
		}
		return Oak
	default:
		if r.Float64() < 0.25 {
			return Pine
		}
		return Oak
	}
}

// checkRoots samples the root disc and sinks the instance to the lowest
// sample; a span above RootTol flags a floating-root error.
func (s *Scatterer) checkRoots(inst *Instance) {
	x, y := inst.X, inst.Y
	minH, maxH := math.Inf(1), math.Inf(-1)
	probe := func(px, py float64) {
		h := s.Ter.Height(px, py)
		if h < minH {
			minH = h
		}
		if h > maxH {
			maxH = h
		}
	}
	probe(x, y)
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		probe(x+math.Cos(a)*s.Params.RootRadius, y+math.Sin(a)*s.Params.RootRadius)
	}
	inst.GroundY = minH
	inst.RootDelta = maxH - minH
	inst.FloatingRoot = inst.RootDelta > s.Params.RootTol
}

// cellRNG derives a deterministic RNG per grid cell, so a cell's content
// depends only on the seed, its coordinates and its own weights. This
// keeps the RNG stream immune to weight changes in neighboring cells,
// which is what makes chunk-level incremental updates exact.
func (s *Scatterer) cellRNG(cx, cy, i, j int) *rand.Rand {
	k1 := uint64(s.Seed)*0x9E3779B97F4A7C15 ^ uint64(int64(cx))*0xBF58476D1CE4E5B9 ^ uint64(int64(i))*0x2545F4914F6CDD1D
	k2 := uint64(int64(cy))*0x94D049BB133111EB ^ uint64(int64(j))*0xD6E8FEB86659FD93 ^ 0xA5A5A5A5A5A5A5A5
	return rand.New(rand.NewPCG(k1, k2))
}

// scatterChunk fills one chunk with a jittered grid of candidate cells.
// Jittered grids keep coverage uniform on slopes, avoiding the gaps and
// clusters a purely random (dart-throwing) distribution produces.
func (s *Scatterer) scatterChunk(cx, cy int) []Instance {
	cs := s.Params.ChunkSize
	cells := int(math.Ceil(cs / s.Params.CellSize))
	if cells < 1 {
		cells = 1
	}
	cell := cs / float64(cells) // align the grid exactly to chunk edges
	ox, oy := float64(cx)*cs, float64(cy)*cs
	var out []Instance
	for j := 0; j < cells; j++ {
		for i := 0; i < cells; i++ {
			r := s.cellRNG(cx, cy, i, j)
			x := ox + (float64(i)+r.Float64())*cell
			y := oy + (float64(j)+r.Float64())*cell
			w := s.Weight(x, y)
			if w <= 0 || r.Float64() > w*s.Params.BaseDensity {
				continue
			}
			// never place on water or on the road, even with weight rounding
			if s.Ter.IsWater(x, y) || s.Road.OnRoad(x, y) {
				continue
			}
			inst := Instance{
				X:       x,
				Y:       y,
				Species: s.pickSpecies(s.Ter.Height(x, y), r),
				Scale:   0.7 + 0.6*r.Float64(),
			}
			s.checkRoots(&inst)
			out = append(out, inst)
		}
	}
	return out
}

// chunk returns the cached or freshly computed instances of a chunk.
func (s *Scatterer) chunk(cx, cy int) []Instance {
	key := [2]int{cx, cy}
	if insts, ok := s.cache[key]; ok {
		s.CacheHits++
		return insts
	}
	insts := s.scatterChunk(cx, cy)
	s.cache[key] = insts
	s.Recomputed++
	return insts
}

// Instances returns all instances over the world rect [0,size]x[0,size],
// using the cache for chunks that are still valid.
func (s *Scatterer) Instances(size float64) []Instance {
	s.Recomputed, s.CacheHits = 0, 0
	n := int(math.Ceil(size / s.Params.ChunkSize))
	var out []Instance
	for cy := 0; cy < n; cy++ {
		for cx := 0; cx < n; cx++ {
			out = append(out, s.chunk(cx, cy)...)
		}
	}
	return out
}

// MoveRoad swaps in a new road and invalidates only the chunks touched by
// the old or the new alignment; every other chunk stays cached, so the
// same seed reproduces identical vegetation away from the edit.
func (s *Scatterer) MoveRoad(rd *road.Road) (invalidated int) {
	affected := s.Road.AffectedChunks(s.Params.ChunkSize)
	for k := range rd.AffectedChunks(s.Params.ChunkSize) {
		affected[k] = struct{}{}
	}
	for k := range affected {
		delete(s.cache, k)
	}
	s.Road = rd
	return len(affected)
}
