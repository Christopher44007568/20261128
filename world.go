package icecrack

import "math"

// Mode selects how the crack network is initiated.
type Mode int

const (
	ModeTherralContraction Mode = iota // distributed thermal-contraction seeds
	ModeImpact                         // a single impact point with radial cracks
	ModeMicroFracture                  // sparse shallow micro-fractures
)

// World is the simulated frozen lake: geometry, stress field, crack network and
// the collidable surface derived from it.
type World struct {
	N      int
	Seed   uint64
	Rng    *Rng
	Lake   *Lake
	Stress *StressField

	Crack    []bool
	Depth    []float64
	Through  []bool // fully penetrated cells (depth >= 1), non-collidable
	Junction []bool // cells where crack branches merge

	active tips

	TipCount      int
	BranchCount   int
	JunctionCount int
	CrackCells    int
}

// NewWorld builds a complete lake and crack network for the given seed.
func NewWorld(n int, seed uint64) *World {
	rng := NewRng(seed)
	lake := GenLake(n, rng)
	stress := BuildStress(lake, rng)
	w := &World{
		N:        n,
		Seed:     seed,
		Rng:      rng,
		Lake:     lake,
		Stress:   stress,
		Crack:    make([]bool, n*n),
		Depth:    make([]float64, n*n),
		Through:  make([]bool, n*n),
		Junction: make([]bool, n*n),
	}
	w.generate()
	return w
}

// Regenerate rebuilds the whole world from a new seed. The collidable surface is
// recomputed from the fresh network, so after regeneration it is again a valid
// connected surface.
func Regenerate(n int, seed uint64) *World {
	return NewWorld(n, seed)
}

func (w *World) maxDist() int {
	m := 1
	for _, d := range w.Lake.Dist {
		if d > m {
			m = d
		}
	}
	return m
}

// addCell commits a crack cell if it preserves sheet connectivity. It reports
// whether the cell was accepted and whether it forms a junction.
func (w *World) addCell(k int, depth float64) (accepted, junction bool) {
	if !w.Lake.Inside[k] || w.Crack[k] {
		return false, false
	}
	if !w.canRemove(k) {
		return false, false
	}

	neighbors := 0
	x, y := k%w.N, k/w.N
	for _, d := range neighbor4 {
		nk := w.Lake.At(x+d.dx, y+d.dy)
		if nk >= 0 && w.Crack[nk] {
			neighbors++
		}
	}
	w.Crack[k] = true
	w.CrackCells++
	w.Depth[k] = clamp(depth, 0, 1)
	if depth >= 1 {
		w.Through[k] = true
	}
	if neighbors >= 2 {
		w.Junction[k] = true
		w.JunctionCount++
	}
	return true, neighbors >= 2
}

// randomInteriorCell picks an inside cell at least minFrac of the way from the
// shore to the lake centre, respecting a minimum Chebyshev spacing.
func (w *World) randomInteriorCell(minFrac float64, minSpacing int, taken []int) int {
	maxD := w.maxDist()
	for attempt := 0; attempt < 400; attempt++ {
		k := w.Rng.Intn(w.N * w.N)
		if !w.Lake.Inside[k] || w.Crack[k] {
			continue
		}
		if float64(w.Lake.Dist[k]) < minFrac*float64(maxD) {
			continue
		}
		x, y := k%w.N, k/w.N
		ok := true
		for _, t := range taken {
			tx, ty := t%w.N, t/w.N
			if absInt(x-tx) <= minSpacing && absInt(y-ty) <= minSpacing {
				ok = false
				break
			}
		}
		if ok {
			return k
		}
	}
	return -1
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// generate seeds the network and runs the growth loop until every tip stops.
func (w *World) generate() {
	taken := make([]int, 0)

	// One impact point with radial rays.
	if impact := w.randomInteriorCell(0.45, 10, taken); impact >= 0 {
		taken = append(taken, impact)
		w.seedImpact(impact)
	}

	// Distributed thermal-contraction seeds, each sending tips along the tension axis.
	thermalCount := w.N / 11
	for i := 0; i < thermalCount; i++ {
		k := w.randomInteriorCell(0.22, 6, taken)
		if k < 0 {
			continue
		}
		taken = append(taken, k)
		w.seedThermal(k)
	}

	// Shallow, short micro-fractures.
	microCount := w.N / 40
	for i := 0; i < microCount; i++ {
		k := w.randomInteriorCell(0.2, 5, taken)
		if k < 0 {
			continue
		}
		taken = append(taken, k)
		w.seedMicro(k)
	}

	w.grow()
}

func (w *World) seedImpact(k int) {
	if ok, _ := w.addCell(k, 0.7); !ok {
		return
	}
	rays := 4 + w.Rng.Intn(3)
	offset := w.Rng.Float64() * 2 * math.Pi
	for i := 0; i < rays; i++ {
		angle := offset + float64(i)*2*math.Pi/float64(rays) + w.Rng.Range(-0.2, 0.2)
		w.spawnTip(k, angle, 1.0, 0.7)
	}
}

func (w *World) seedThermal(k int) {
	depth := w.Rng.Range(0.22, 0.4)
	if ok, _ := w.addCell(k, depth); !ok {
		return
	}
	angle := w.Stress.BaseAngle + w.Rng.Range(-1.0, 1.0)
	w.spawnTip(k, angle, w.Rng.Range(1.1, 1.4), depth)
	if w.Rng.Float64() < 0.7 {
		w.spawnTip(k, angle+math.Pi, w.Rng.Range(1.0, 1.3), depth)
	}
}

func (w *World) seedMicro(k int) {
	depth := w.Rng.Range(0.12, 0.24)
	if ok, _ := w.addCell(k, depth); !ok {
		return
	}
	w.spawnTip(k, w.Rng.Float64()*2*math.Pi, w.Rng.Range(0.35, 0.55), depth)
}

// Collidable is the surface that remains safe to stand / collide on: every
// inside cell that has not been fully penetrated by a crack.
type Collidable struct {
	Mask      []bool
	Count     int
	Connected bool
}

// CollidableSurface rebuilds the collision mask from the current crack network.
func (w *World) CollidableSurface() *Collidable {
	mask := make([]bool, w.N*w.N)
	count := 0
	for k := range mask {
		if w.Lake.Inside[k] && !w.Through[k] {
			mask[k] = true
			count++
		}
	}
	c := &Collidable{Mask: mask, Count: count}
	c.Connected = count == floodCount(w.N, mask)
	return c
}

// Validate checks all structural invariants of the generated world.
func (w *World) Validate() error {
	for k := 0; k < w.N*w.N; k++ {
		if w.Crack[k] && !w.Lake.Inside[k] {
			return errf("crack cell %d lies outside the lake shore", k)
		}
		if w.Crack[k] && (w.Depth[k] <= 0 || w.Depth[k] > 1) {
			return errf("crack cell %d has invalid depth %v", k, w.Depth[k])
		}
	}
	ice := make([]bool, w.N*w.N)
	iceCount := 0
	for k := range ice {
		if w.Lake.Inside[k] && !w.Crack[k] {
			ice[k] = true
			iceCount++
		}
	}
	if iceCount == 0 || floodCount(w.N, ice) != iceCount {
		return errf("remaining ice sheet is not one connected surface")
	}
	coll := w.CollidableSurface()
	if !coll.Connected {
		return errf("collidable surface is disconnected")
	}
	if w.BranchCount == 0 || w.JunctionCount == 0 {
		return errf("network has no branching: branches=%d junctions=%d",
			w.BranchCount, w.JunctionCount)
	}
	return nil
}

func floodCount(n int, passable []bool) int {
	start := -1
	for k, ok := range passable {
		if ok {
			start = k
			break
		}
	}
	if start < 0 {
		return 0
	}
	seen := make([]bool, n*n)
	stack := []int{start}
	seen[start] = true
	count := 0
	for len(stack) > 0 {
		k := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		count++
		x, y := k%n, k/n
		for _, d := range neighbor4 {
			nk := n*(y+d.dy) + (x + d.dx)
			if x+d.dx < 0 || y+d.dy < 0 || x+d.dx >= n || y+d.dy >= n {
				continue
			}
			if passable[nk] && !seen[nk] {
				seen[nk] = true
				stack = append(stack, nk)
			}
		}
	}
	return count
}
