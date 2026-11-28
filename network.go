package main

import (
	"fmt"
	"math/rand"
)

// Conflict marks a cell where two pipes' occupancy volumes overlap
// without a declared joint.
type Conflict struct {
	At    Point
	PipeA int
	PipeB int
}

// Network holds the world, all routed pipes and detected conflicts.
type Network struct {
	World      *World
	Pipes      []*Pipe
	Conflicts  []Conflict
	BendPen    int
	bodyDilate int // max body dilation seen; reserves mutual clearance
}

func NewNetwork(w *World) *Network {
	return &Network{World: w, BendPen: 3}
}

// dilate returns the Chebyshev radius (in cells) a pipe body
// reserves around its centerline.
func dilate(radius float64) int {
	d := int(radius + 0.999)
	if d < 0 {
		d = 0
	}
	return d
}

// RoutePipe routes a pipe from start to goal and commits it to the
// network. If jointTo >= 0, goal must be a cell of that pipe and a
// tee joint is recorded there. Returns nil when routing fails or the
// path would self-intersect at tight bends.
func (n *Network) RoutePipe(start, goal Point, radius, connRad float64, jointTo int) *Pipe {
	jointOwner := -1
	if jointTo >= 0 {
		jointOwner = n.Pipes[jointTo].ID
	}
	// the joint approach window must span the host's full reserved
	// clearance zone (2x body dilation) so the branch can dive in
	path, ok := routeAStar(n.World, start, goal, n.BendPen, jointOwner, 2*n.bodyDilate)
	if !ok {
		return nil
	}
	if selfIntersects(path, radius) {
		return nil
	}
	p := &Pipe{
		ID:      len(n.Pipes) + 1,
		Cells:   path,
		Radius:  radius,
		ConnRad: connRad,
		JointAt: -1,
		JointTo: jointTo,
	}
	if jointTo >= 0 {
		target := n.Pipes[jointTo]
		jointIdx := -1
		for i, c := range target.Cells {
			if c == goal {
				jointIdx = i
				break
			}
		}
		if jointIdx < 0 {
			return nil // joint would dangle: goal not on target pipe
		}
		p.JointAt = len(path) - 1
	}
	p.Segments = toSegments(path)
	n.Pipes = append(n.Pipes, p)
	if d := dilate(radius); d > n.bodyDilate {
		n.bodyDilate = d
	}
	n.commitOccupancy(p)
	return p
}

// commitOccupancy reserves the dilated pipe body in the world grid,
// expanded by bodyDilate so a later pipe's centerline keeps enough
// distance for both bodies not to overlap. Cells already owned by
// the joint target stay shared at the joint.
func (n *Network) commitOccupancy(p *Pipe) {
	d := dilate(p.Radius) + n.bodyDilate
	for _, c := range p.Cells {
		for dy := -d; dy <= d; dy++ {
			for dx := -d; dx <= d; dx++ {
				q := Point{c.X + dx, c.Y + dy}
				if !n.World.InBounds(q) || n.World.IsWall(q) {
					continue
				}
				if n.World.occupied[n.World.idx(q)] == 0 {
					n.World.occupied[n.World.idx(q)] = p.ID
				}
			}
		}
	}
}

// DetectConflicts finds overlaps between different pipes' dilated
// bodies, excluding declared tee joints.
func (n *Network) DetectConflicts() {
	n.Conflicts = nil
	owner := map[Point][]int{}
	for _, p := range n.Pipes {
		d := dilate(p.Radius)
		for _, c := range p.Cells {
			for dy := -d; dy <= d; dy++ {
				for dx := -d; dx <= d; dx++ {
					q := Point{c.X + dx, c.Y + dy}
					if !n.World.InBounds(q) {
						continue
					}
					owner[q] = append(owner[q], p.ID)
				}
			}
		}
	}
	seen := map[Point]bool{}
	for q, ids := range owner {
		if len(ids) < 2 || seen[q] {
			continue
		}
		distinct := map[int]bool{}
		for _, id := range ids {
			distinct[id] = true
		}
		if len(distinct) < 2 {
			continue
		}
		var pair []int
		for id := range distinct {
			pair = append(pair, id)
		}
		a, b := pair[0], pair[1]
		if n.isJointCell(q, a, b) {
			continue
		}
		n.Conflicts = append(n.Conflicts, Conflict{At: q, PipeA: a, PipeB: b})
		seen[q] = true
	}
}

// isJointCell reports whether q lies inside the merge zone of a
// declared tee joint shared by pipes a and b.
func (n *Network) isJointCell(q Point, a, b int) bool {
	for _, p := range n.Pipes {
		if p.JointTo < 0 || p.JointAt < 0 {
			continue
		}
		host := n.Pipes[p.JointTo].ID
		jc := p.Cells[p.JointAt]
		dx := q.X - jc.X
		if dx < 0 {
			dx = -dx
		}
		dy := q.Y - jc.Y
		if dy < 0 {
			dy = -dy
		}
		merge := 2*n.bodyDilate + dilate(p.Radius)
		if dx > merge || dy > merge {
			continue
		}
		if (p.ID == a && host == b) || (p.ID == b && host == a) {
			return true
		}
	}
	return false
}

// AddRandomPipes routes count pipes. With probability branchProb a
// new pipe tees onto a random cell of an existing pipe; otherwise it
// connects two random free endpoints. Failed routes are retried.
func (n *Network) AddRandomPipes(rng *rand.Rand, count int, radius, connRad, branchProb float64) {
	tries := 0
	for len(n.Pipes) < count && tries < count*200 {
		tries++
		start, ok := n.World.RandomFreeCell(rng)
		if !ok {
			continue
		}
		jointTo := -1
		var goal Point
		if len(n.Pipes) > 0 && rng.Float64() < branchProb {
			host := n.Pipes[rng.Intn(len(n.Pipes))]
			if len(host.Cells) < 4 {
				continue
			}
			goal = host.Cells[1+rng.Intn(len(host.Cells)-2)]
			jointTo = int(host.ID) - 1
			if goal == start || !n.jointZoneClear(goal, host.ID, radius) {
				continue
			}
		} else {
			goal, ok = n.World.RandomFreeCell(rng)
			if !ok || goal == start {
				continue
			}
		}
		if manhattan(start, goal) < 6 {
			continue
		}
		n.RoutePipe(start, goal, radius, connRad, jointTo)
	}
}

// jointZoneClear reports whether a tee joint at goal on host would
// keep its merge zone free of other pipes' occupancy, so two
// branches cannot fuse into each other.
func (n *Network) jointZoneClear(goal Point, hostID int, radius float64) bool {
	merge := 2*n.bodyDilate + dilate(radius)
	for dy := -merge; dy <= merge; dy++ {
		for dx := -merge; dx <= merge; dx++ {
			q := Point{goal.X + dx, goal.Y + dy}
			if !n.World.InBounds(q) {
				continue
			}
			occ := n.World.Occupant(q)
			if occ != 0 && occ != hostID {
				return false
			}
		}
	}
	return true
}

// ForceStraightPipe places a pipe along a naive L-shaped path that
// ignores walls and occupancy. Used to demonstrate conflict
// highlighting; the pipe is committed without rerouting.
func (n *Network) ForceStraightPipe(a, b Point, radius, connRad float64) *Pipe {
	var path []Point
	x, y := a.X, a.Y
	path = append(path, Point{x, y})
	for x != b.X {
		x += sign(b.X - x)
		path = append(path, Point{x, y})
	}
	for y != b.Y {
		y += sign(b.Y - y)
		path = append(path, Point{x, y})
	}
	p := &Pipe{
		ID:      len(n.Pipes) + 1,
		Cells:   path,
		Radius:  radius,
		ConnRad: connRad,
		JointAt: -1,
		JointTo: -1,
	}
	p.Segments = toSegments(path)
	n.Pipes = append(n.Pipes, p)
	return p
}

// ValidateJoints returns an error if any tee joint does not land on
// its host pipe (dangling joint).
func (n *Network) ValidateJoints() error {
	for _, p := range n.Pipes {
		if p.JointTo < 0 {
			continue
		}
		if p.JointAt < 0 || p.JointAt >= len(p.Cells) {
			return fmt.Errorf("pipe %d: joint index out of range", p.ID)
		}
		host := n.Pipes[p.JointTo]
		jc := p.Cells[p.JointAt]
		onHost := false
		for _, c := range host.Cells {
			if c == jc {
				onHost = true
				break
			}
		}
		if !onHost {
			return fmt.Errorf("pipe %d: dangling joint at %v not on pipe %d", p.ID, jc, host.ID)
		}
	}
	return nil
}
