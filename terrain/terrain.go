package terrain

import (
	"fmt"
	"math"
	"sort"
)

// Terrain owns one seed's height field, drainage snapshot, and incremental
// erosion state. A different seed must be built as a new Terrain.
type Terrain struct {
	Config              Config
	Initial             []float64
	Conditioned         []float64
	Heights             []float64
	Flow                *FlowNetwork
	Accumulation        []float64
	RiverThreshold      float64
	CompletedIterations int
	ChangedCells        int

	active    []int32
	next      []int32
	changed   []bool
	nextMark  []uint32
	markEpoch uint32
}

// New generates a seeded mountain height field, conditions its depressions,
// and freezes the resulting drainage network. No hydrology is shared between
// Terrain instances.
func New(cfg Config) (*Terrain, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	raw := GenerateMountains(cfg.Width, cfg.Height, cfg.Seed)
	routed := routingSurface(raw, cfg.Width, cfg.Height, cfg.Seed)
	flow, conditioned, err := BuildFlowNetwork(
		cfg.Width, cfg.Height, cfg.Seed, routed, cfg.DepressionEpsilon,
	)
	if err != nil {
		return nil, fmt.Errorf("build flow network: %w", err)
	}
	t := &Terrain{
		Config:       cfg,
		Initial:      raw,
		Conditioned:  conditioned,
		Heights:      append([]float64(nil), raw...),
		Flow:         flow,
		Accumulation: flow.Accumulate(),
		changed:      make([]bool, cfg.Width*cfg.Height),
		nextMark:     make([]uint32, cfg.Width*cfg.Height),
		markEpoch:    1,
	}
	t.RiverThreshold = t.riverThreshold()
	t.seedActiveChannels()
	return t, nil
}

func (t *Terrain) riverThreshold() float64 {
	values := append([]float64(nil), t.Accumulation...)
	sort.Float64s(values)
	pos := int((float64(len(values) - 1)) * t.Config.RiverPercentile)
	threshold := values[pos]
	if threshold < t.Config.MinRiverFlow {
		threshold = t.Config.MinRiverFlow
	}
	return threshold
}

func (t *Terrain) seedActiveChannels() {
	t.markEpoch++
	for i, flow := range t.Accumulation {
		if flow < t.RiverThreshold {
			continue
		}
		t.enqueue(i)
	}
	t.active = t.next
	t.next = make([]int32, 0, len(t.active))
}

func (t *Terrain) enqueue(index int) {
	if index < 0 || index >= len(t.nextMark) {
		return
	}
	if t.nextMark[index] == t.markEpoch {
		return
	}
	t.nextMark[index] = t.markEpoch
	t.next = append(t.next, int32(index))
}

// Step performs exactly one erosion iteration over the current local dirty
// set. The caller controls the budget by calling it a fixed number of times.
func (t *Terrain) Step() {
	if len(t.active) == 0 {
		t.CompletedIterations++
		return
	}
	t.markEpoch++
	if t.markEpoch == 0 {
		clear(t.nextMark)
		t.markEpoch = 1
	}
	t.next = t.next[:0]

	for _, rawIndex := range t.active {
		i := int(rawIndex)
		r := t.Flow.Receiver[i]
		if r < 0 {
			continue
		}
		drop := t.Heights[i] - t.Heights[int(r)]
		if drop <= 0 {
			continue
		}
		slope := drop / float64(t.Flow.EdgeLength[i])
		capacity := t.Config.ErosionRate * math.Sqrt(t.Accumulation[i]) * slope
		limit := drop * 0.22
		if capacity > limit {
			capacity = limit
		}
		if capacity <= 1e-12 {
			continue
		}

		t.Heights[i] -= capacity
		if !t.changed[i] {
			t.changed[i] = true
			t.ChangedCells++
		}
		if !t.Flow.Outlet[int(r)] {
			t.Heights[int(r)] += capacity * t.Config.DepositionRate
			if !t.changed[int(r)] {
				t.changed[int(r)] = true
				t.ChangedCells++
			}
		}
		t.depositOnBank(i, int(r), capacity*t.Config.DepositionRate*0.45)

		t.enqueue(i)
		t.enqueue(int(r))
	}

	t.active, t.next = t.next, t.active[:0]
	t.CompletedIterations++
}

func (t *Terrain) depositOnBank(channel, receiver int, amount float64) {
	if amount <= 1e-14 {
		return
	}
	x, y := channel%t.Config.Width, channel/t.Config.Width
	best := -1
	bestHeight := math.Inf(1)
	bankFlow := t.RiverThreshold * 0.8
	for _, nb := range neighbors8(t.Config.Width, t.Config.Height, x, y) {
		i := nb.index
		if i == receiver || t.Flow.Outlet[i] || t.Accumulation[i] >= bankFlow {
			continue
		}
		if t.Heights[i] < bestHeight {
			best, bestHeight = i, t.Heights[i]
		}
	}
	if best < 0 {
		return
	}
	t.Heights[best] += amount
	if !t.changed[best] {
		t.changed[best] = true
		t.ChangedCells++
	}
}

// ErodeFixed advances the simulation by exactly iterations steps. It never
// loops until convergence, which keeps frame cost and output deterministic.
func (t *Terrain) ErodeFixed(iterations int) {
	if iterations < 0 {
		iterations = 0
	}
	for i := 0; i < iterations; i++ {
		t.Step()
	}
}

// MaxDrop returns the largest absolute signed erosion change.
func (t *Terrain) MaxDrop() float64 {
	maxDrop := 0.0
	for i := range t.Initial {
		drop := math.Abs(t.Initial[i] - t.Heights[i])
		if drop > maxDrop {
			maxDrop = drop
		}
	}
	return maxDrop
}

// RiverCellCount counts the visible drainage network above the threshold.
func (t *Terrain) RiverCellCount() int {
	count := 0
	for _, flow := range t.Accumulation {
		if flow >= t.RiverThreshold {
			count++
		}
	}
	return count
}

// AllPathsReachOutlet is an explicit safety check used by the CLI and tests.
func (t *Terrain) AllPathsReachOutlet() error {
	return t.Flow.Validate()
}
