package main

import (
	"container/heap"
	"math"
)

// Pipe is one routed branch of the network.
type Pipe struct {
	ID       int
	Cells    []Point // orthogonal centerline, cell granularity
	Radius   float64 // pipe body radius, in cell units
	ConnRad  float64 // connection (via) radius at endpoints/joints
	JointAt  int     // index into Cells of the tee joint, -1 if none
	JointTo  int     // pipe ID the tee connects to, -1 if none
	Segments []Segment
}

// Segment is a straight run of the centerline between bends.
type Segment struct {
	A, B Point
}

var dirs = []Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func manhattan(a, b Point) int {
	dx := a.X - b.X
	if dx < 0 {
		dx = -dx
	}
	dy := a.Y - b.Y
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

type prioItem struct {
	p    Point
	dir  int // arrival direction, -1 at start
	g, f int
}

type prioQueue []prioItem

func (q prioQueue) Len() int           { return len(q) }
func (q prioQueue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q prioQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *prioQueue) Push(x any)        { *q = append(*q, x.(prioItem)) }
func (q *prioQueue) Pop() any {
	old := *q
	n := len(old)
	it := old[n-1]
	*q = old[:n-1]
	return it
}

// routeAStar finds an orthogonal path from start to goal over free
// cells. The goal cell itself may be occupied (tee joint onto an
// existing pipe); cells owned by jointOwner within jointRad of the
// goal are also passable so the branch can dive into the joint
// through the host's clearance zone. A bend penalty keeps the path
// from wiggling, reducing sharp turns.
func routeAStar(w *World, start, goal Point, bendPenalty, jointOwner, jointRad int) ([]Point, bool) {
	if !w.InBounds(start) || !w.InBounds(goal) {
		return nil, false
	}
	if w.IsWall(start) || w.IsWall(goal) {
		return nil, false
	}
	type state struct {
		p   Point
		dir int // arrival direction, -1 at start
	}
	startState := state{start, -1}
	gScore := map[state]int{startState: 0}
	came := map[state]state{}
	pq := &prioQueue{{p: start, dir: -1, g: 0, f: manhattan(start, goal)}}
	heap.Init(pq)
	var end state
	found := false
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(prioItem)
		cs := state{cur.p, cur.dir}
		if g, ok := gScore[cs]; ok && cur.g > g {
			continue // stale queue entry
		}
		if cur.p == goal {
			end = cs
			found = true
			break
		}
		for di, d := range dirs {
			np := Point{cur.p.X + d.X, cur.p.Y + d.Y}
			if !w.InBounds(np) || w.IsWall(np) {
				continue
			}
			if occ := w.Occupant(np); occ != 0 {
				nearJoint := jointOwner > 0 && occ == jointOwner && chebyshev(np, goal) <= jointRad
				if np != goal && !nearJoint {
					continue
				}
			}
			ng := cur.g + 1
			if cur.dir >= 0 && cur.dir != di {
				ng += bendPenalty
			}
			ns := state{np, di}
			if old, ok := gScore[ns]; !ok || ng < old {
				gScore[ns] = ng
				came[ns] = cs
				heap.Push(pq, prioItem{p: np, dir: di, g: ng, f: ng + manhattan(np, goal)})
			}
		}
	}
	if !found {
		return nil, false
	}
	path := []Point{end.p}
	for s := end; ; {
		prev, ok := came[s]
		if !ok {
			break
		}
		path = append(path, prev.p)
		s = prev
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path, true
}

func chebyshev(a, b Point) int {
	dx := a.X - b.X
	if dx < 0 {
		dx = -dx
	}
	dy := a.Y - b.Y
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}

// selfIntersects reports whether non-adjacent cells of the path come
// closer than 2*radius, which would make the pipe body overlap
// itself at tight bends (U-turns with insufficient spacing).
func selfIntersects(path []Point, radius float64) bool {
	need := int(math.Ceil(2 * radius))
	seen := make(map[Point]int, len(path))
	for i, p := range path {
		for d := 1; d <= need; d++ {
			for _, off := range []Point{{d, 0}, {-d, 0}, {0, d}, {0, -d}} {
				if j, ok := seen[Point{p.X + off.X, p.Y + off.Y}]; ok && i-j > d {
					return true
				}
			}
		}
		if _, ok := seen[p]; ok {
			return true // exact revisit
		}
		seen[p] = i
	}
	return false
}

// toSegments collapses the cell path into straight runs.
func toSegments(path []Point) []Segment {
	if len(path) < 2 {
		return nil
	}
	var segs []Segment
	a := path[0]
	dx := sign(path[1].X - path[0].X)
	dy := sign(path[1].Y - path[0].Y)
	for i := 1; i < len(path); i++ {
		ndx := sign(path[i].X - path[i-1].X)
		ndy := sign(path[i].Y - path[i-1].Y)
		if ndx != dx || ndy != dy {
			segs = append(segs, Segment{a, path[i-1]})
			a = path[i-1]
			dx, dy = ndx, ndy
		}
	}
	segs = append(segs, Segment{a, path[len(path)-1]})
	return segs
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
