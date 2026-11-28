package terrain

import (
	"container/heap"
	"fmt"
	"math"
)

// FlowNetwork is an immutable drainage snapshot. Keeping it fixed while the
// height field is eroded prevents river channels from wandering between frames.
type FlowNetwork struct {
	Width      int
	Height     int
	Seed       uint64
	Receiver   []int32
	Outlet     []bool
	EdgeLength []float32
	ChildStart []int32
	Children   []int32
	Order      []int32
	Filled     []float64
}

type floodItem struct {
	index int32
	level float64
}

type floodHeap []floodItem

func (h floodHeap) Len() int { return len(h) }
func (h floodHeap) Less(i, j int) bool {
	if h[i].level == h[j].level {
		return h[i].index < h[j].index
	}
	return h[i].level < h[j].level
}
func (h floodHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *floodHeap) Push(v any)   { *h = append(*h, v.(floodItem)) }
func (h *floodHeap) Pop() any {
	old := *h
	item := old[len(old)-1]
	*h = old[:len(old)-1]
	return item
}

// BuildFlowNetwork conditions depressions and constructs a D8 drainage tree
// rooted at the open map boundary. Every non-boundary cell receives one lower
// neighbor, so a path can never cycle or terminate in the interior.
func BuildFlowNetwork(width, height int, seed uint64, heights []float64, epsilon float64) (*FlowNetwork, []float64, error) {
	n := width * height
	if width < 3 || height < 3 || len(heights) != n {
		return nil, nil, fmt.Errorf("invalid height field: %dx%d with %d values", width, height, len(heights))
	}
	if epsilon <= 0 {
		return nil, nil, fmt.Errorf("depression epsilon must be positive")
	}

	filled := append([]float64(nil), heights...)
	visited := make([]bool, n)
	parent := make([]int32, n)
	for i := range parent {
		parent[i] = -1
	}
	q := make(floodHeap, 0, 2*width+2*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if x != 0 && x != width-1 && y != 0 && y != height-1 {
				continue
			}
			i := y*width + x
			visited[i] = true
			heap.Push(&q, floodItem{index: int32(i), level: filled[i]})
		}
	}

	order := make([]int32, 0, n)
	for q.Len() > 0 {
		item := heap.Pop(&q).(floodItem)
		i := int(item.index)
		order = append(order, item.index)
		x, y := i%width, i/width
		for _, nb := range neighbors8(width, height, x, y) {
			if visited[nb.index] {
				continue
			}
			visited[nb.index] = true
			filled[nb.index] = math.Max(heights[nb.index], filled[i]+epsilon)
			parent[nb.index] = int32(i)
			heap.Push(&q, floodItem{index: int32(nb.index), level: filled[nb.index]})
		}
	}
	if len(order) != n {
		return nil, nil, fmt.Errorf("flood fill visited %d of %d cells", len(order), n)
	}

	receiver := make([]int32, n)
	edgeLength := make([]float32, n)
	outlet := make([]bool, n)
	for i := range receiver {
		receiver[i] = -1
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			i := y*width + x
			isBoundary := x == 0 || x == width-1 || y == 0 || y == height-1
			if isBoundary {
				outlet[i] = true
				continue
			}
			best := int32(-1)
			bestLevel := math.Inf(1)
			bestScore := math.Inf(1)
			for _, nb := range neighbors8(width, height, x, y) {
				if !visited[nb.index] {
					continue
				}
				level := filled[nb.index]
				if level >= filled[i]-epsilon*0.05 {
					continue
				}
				nx, ny := nb.index%width, nb.index/width
				distance := math.Hypot(float64(x-nx), float64(y-ny))
				jitter := (hashUnit(seed^0xa0761d6478bd642f, x*8+nx, y*8+ny) - 0.5) * 0.0032
				score := (filled[i]-level)/distance + jitter
				if score < bestScore {
					best, bestLevel, bestScore = int32(nb.index), level, score
				}
			}
			if best < 0 {
				best = parent[i]
				if best >= 0 {
					bestLevel = filled[best]
				}
			}
			if best < 0 || bestLevel >= filled[i]-epsilon*0.05 {
				return nil, nil, fmt.Errorf("cell %d has no downslope outlet after conditioning", i)
			}
			receiver[i] = best
			bestInt := int(best)
			dx, dy := x-bestInt%width, y-bestInt/width
			edgeLength[i] = float32(math.Sqrt(float64(dx*dx + dy*dy)))
		}
	}

	start := make([]int32, n+1)
	for _, r := range receiver {
		if r >= 0 {
			start[r+1]++
		}
	}
	for i := 1; i <= n; i++ {
		start[i] += start[i-1]
	}
	children := make([]int32, n)
	cursor := append([]int32(nil), start...)
	for i, r := range receiver {
		if r < 0 {
			continue
		}
		children[cursor[r]] = int32(i)
		cursor[r]++
	}

	flow := &FlowNetwork{
		Width:      width,
		Height:     height,
		Seed:       seed,
		Receiver:   receiver,
		Outlet:     outlet,
		EdgeLength: edgeLength,
		ChildStart: start,
		Children:   children,
		Order:      order,
		Filled:     filled,
	}
	if err := flow.Validate(); err != nil {
		return nil, nil, err
	}
	return flow, filled, nil
}

// Accumulate computes flow accumulation on the fixed tree. Each cell starts
// with one unit of rainfall and passes its total to its receiver.
func (f *FlowNetwork) Accumulate() []float64 {
	acc := make([]float64, len(f.Receiver))
	for i := range acc {
		acc[i] = 1
	}
	for k := len(f.Order) - 1; k >= 0; k-- {
		i := f.Order[k]
		r := f.Receiver[i]
		if r >= 0 {
			acc[r] += acc[i]
		}
	}
	return acc
}

// PathToOutlet follows the fixed receiver links and verifies every step is a
// neighbor. The path includes start and the terminating boundary cell.
func (f *FlowNetwork) PathToOutlet(start int, limit int) ([]int32, error) {
	if start < 0 || start >= len(f.Receiver) {
		return nil, fmt.Errorf("start cell %d is outside the grid", start)
	}
	if limit <= 0 || limit > len(f.Receiver) {
		limit = len(f.Receiver)
	}
	path := make([]int32, 0, 32)
	seen := make(map[int32]struct{}, 32)
	cur := int32(start)
	for len(path) < limit {
		if _, exists := seen[cur]; exists {
			return nil, fmt.Errorf("flow cycle at cell %d", cur)
		}
		seen[cur] = struct{}{}
		path = append(path, cur)
		if f.Outlet[cur] {
			return path, nil
		}
		next := f.Receiver[cur]
		if next < 0 {
			return nil, fmt.Errorf("flow path stops in the interior at cell %d", cur)
		}
		if !areNeighbors8(f.Width, f.Height, int(cur), int(next)) {
			return nil, fmt.Errorf("non-neighbor flow %d -> %d", cur, next)
		}
		cur = next
	}
	return nil, fmt.Errorf("flow path from %d exceeds %d cells", start, limit)
}

// Validate checks invariants that the renderer and erosion step rely on.
func (f *FlowNetwork) Validate() error {
	n := f.Width * f.Height
	if len(f.Receiver) != n || len(f.Outlet) != n || len(f.Filled) != n {
		return fmt.Errorf("flow network arrays do not match %dx%d", f.Width, f.Height)
	}
	if len(f.Order) != n {
		return fmt.Errorf("flow order has %d cells, want %d", len(f.Order), n)
	}
	outlets := 0
	for i, r := range f.Receiver {
		if f.Outlet[i] {
			outlets++
			if r != -1 {
				return fmt.Errorf("outlet %d drains to %d", i, r)
			}
			continue
		}
		if r < 0 || r >= int32(n) {
			return fmt.Errorf("interior cell %d has invalid receiver %d", i, r)
		}
		if !areNeighbors8(f.Width, f.Height, i, int(r)) {
			return fmt.Errorf("flow %d -> %d is not a neighbor", i, r)
		}
		if f.Filled[r] >= f.Filled[i] {
			return fmt.Errorf("flow does not descend at %d -> %d", i, r)
		}
	}
	if outlets != 2*f.Width+2*f.Height-4 {
		return fmt.Errorf("found %d boundary outlets", outlets)
	}
	position := make([]int32, n)
	for pos, i := range f.Order {
		position[i] = int32(pos)
	}
	depth := make([]int32, n)
	for _, i := range f.Order {
		r := f.Receiver[i]
		if r < 0 {
			continue
		}
		if position[r] >= position[i] {
			return fmt.Errorf("receiver %d is not earlier in flood order than %d", r, i)
		}
		depth[i] = depth[r] + 1
		if depth[i] > int32(n) {
			return fmt.Errorf("flow path from %d exceeds grid size", i)
		}
	}
	return nil
}

type neighbor struct {
	index int
}

func neighbors8(width, height, x, y int) []neighbor {
	nb := make([]neighbor, 0, 8)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if nx >= 0 && nx < width && ny >= 0 && ny < height {
				nb = append(nb, neighbor{index: ny*width + nx})
			}
		}
	}
	return nb
}

func areNeighbors8(width, height, a, b int) bool {
	ax, ay := a%width, a/width
	bx, by := b%width, b/width
	dx, dy := ax-bx, ay-by
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx <= 1 && dy <= 1 && (dx != 0 || dy != 0)
}
