package main

import (
	"math"
)

type ClipPlane struct {
	Enabled bool
	Normal  Vec3
	Offset  float64
}

type TraversalStats struct {
	NodesVisited  int
	BranchVisits  int
	LeafVisits    int
	EmptySkips    int
	BoundingTests int
}

type TraceHit struct {
	T        float64
	Point    Vec3
	Normal   Vec3
	Node     int32
	Material Material
	ExitFace bool
}

type TraceResult struct {
	Hit      bool
	TraceHit TraceHit
	Stats    TraversalStats
	Visited  []int32
}

func TraceRay(tree *Octree, ray Ray, clip ClipPlane) TraceResult {
	return traceRay(tree, ray, clip, true)
}

func TraceRayFast(tree *Octree, ray Ray, clip ClipPlane) TraceResult {
	return traceRay(tree, ray, clip, false)
}

func traceRay(tree *Octree, ray Ray, clip ClipPlane, collectVisits bool) TraceResult {
	ray.Dir = ray.Dir.Normalize()
	if ray.Dir.Length() < 0.5 {
		return TraceResult{}
	}
	if tree == nil || tree.Root == noNode {
		return TraceResult{}
	}
	if clip.Enabled {
		clip.Normal = clip.Normal.Normalize()
		if clip.Normal.Length() < 0.5 {
			clip.Enabled = false
		}
	}

	tracer := rayTracer{
		tree:          tree,
		ray:           ray,
		clip:          clip,
		collectVisits: collectVisits,
	}
	boxHit := IntersectBox(ray, tree.Bounds, 0, math.Inf(1))
	if !boxHit.Hit {
		return TraceResult{}
	}
	t0, t1 := boxHit.Enter, boxHit.Exit
	t0, t1, ok := clipInterval(ray, clip, t0, t1)
	if !ok || t1 <= t0 {
		return TraceResult{}
	}
	tracer.walk(tree.Root, tree.Bounds.Min, tree.Bounds.Size().X, t0, t1)
	return TraceResult{
		Hit:      tracer.hit,
		TraceHit: tracer.traceHit,
		Stats:    tracer.stats,
		Visited:  tracer.visited,
	}
}

type rayTracer struct {
	tree          *Octree
	ray           Ray
	clip          ClipPlane
	hit           bool
	traceHit      TraceHit
	stats         TraversalStats
	visited       []int32
	collectVisits bool
}

func clipInterval(ray Ray, clip ClipPlane, t0, t1 float64) (float64, float64, bool) {
	if !clip.Enabled {
		return t0, t1, true
	}
	value := clip.Normal.Dot(ray.Origin) - clip.Offset
	slope := clip.Normal.Dot(ray.Dir)
	if math.Abs(slope) < 1e-14 {
		if value > 0 {
			return 0, 0, false
		}
		return t0, t1, true
	}
	boundary := -value / slope
	if slope > 0 {
		t1 = math.Min(t1, boundary)
	} else {
		t0 = math.Max(t0, boundary)
	}
	return t0, t1, t0 <= t1
}

func (tr *rayTracer) walk(index int32, min Vec3, size float64, t0, t1 float64) {
	if tr.hit || index == noNode || size <= 0 || t1 < t0 {
		return
	}
	node := &tr.tree.Nodes[index]
	tr.stats.NodesVisited++
	if tr.collectVisits {
		tr.visited = append(tr.visited, index)
	}
	switch node.Kind {
	case NodeLeaf:
		tr.stats.LeafVisits++
		tr.testLeaf(index, node, min, size, t0, t1)
	case NodeBranch:
		tr.stats.BranchVisits++
		tr.walkChildren(node, min, size, t0, t1)
	}
}

func (tr *rayTracer) testLeaf(index int32, node *Node, min Vec3, size float64, t0, t1 float64) {
	max := min.Add(V(size, size, size))
	box := Box{Min: min, Max: max}
	full := IntersectBox(tr.ray, box, math.Inf(-1), math.Inf(1))
	if !full.Hit {
		return
	}
	tr.stats.BoundingTests++

	inside := strictInside(tr.ray.Origin, box)
	tolerance := 1e-9 * math.Max(1, math.Abs(t1))
	normal := full.EnterNormal
	hitT := full.Enter
	exitFace := false

	if inside {
		exitFace = true
		hitT = full.Exit
		normal = full.ExitNormal
		switch {
		case tr.clip.Enabled && t0 > tolerance:
			hitT = t0
			normal = tr.clip.Normal
		case t1 < full.Exit-tolerance:
			hitT = t1
			normal = tr.clip.Normal
		}
	} else if tr.clip.Enabled && t0 > full.Enter+tolerance {
		hitT = t0
		normal = tr.clip.Normal
	}

	if hitT < t0-tolerance || hitT > t1+tolerance {
		return
	}
	tr.hit = true
	tr.traceHit = TraceHit{
		T:        hitT,
		Point:    tr.ray.At(hitT),
		Normal:   normal,
		Node:     index,
		Material: node.Material,
		ExitFace: exitFace,
	}
}

func strictInside(p Vec3, box Box) bool {
	const eps = 1e-12
	return p.X > box.Min.X+eps && p.X < box.Max.X-eps &&
		p.Y > box.Min.Y+eps && p.Y < box.Max.Y-eps &&
		p.Z > box.Min.Z+eps && p.Z < box.Max.Z-eps
}

func (tr *rayTracer) walkChildren(node *Node, min Vec3, size float64, t0, t1 float64) {
	half := size * 0.5
	sample := tr.ray.At(t0).Add(tr.ray.Dir.Mul(size * 1e-10))
	local := Vec3{
		X: (sample.X - min.X) / size,
		Y: (sample.Y - min.Y) / size,
		Z: (sample.Z - min.Z) / size,
	}.Clamp(0, 1)

	var cell [3]int
	if local.X >= 0.5 {
		cell[0] = 1
	}
	if local.Y >= 0.5 {
		cell[1] = 1
	}
	if local.Z >= 0.5 {
		cell[2] = 1
	}

	tMax := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	tDelta := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	step := [3]int{0, 0, 0}
	origin := tr.ray.At(t0)
	axes := [3]float64{origin.X, origin.Y, origin.Z}
	mins := [3]float64{min.X, min.Y, min.Z}
	dirs := [3]float64{tr.ray.Dir.X, tr.ray.Dir.Y, tr.ray.Dir.Z}

	for axis := 0; axis < 3; axis++ {
		if math.Abs(dirs[axis]) < 1e-15 {
			continue
		}
		if dirs[axis] > 0 {
			step[axis] = 1
			boundary := mins[axis] + float64(cell[axis]+1)*half
			tMax[axis] = t0 + (boundary-axes[axis])/dirs[axis]
		} else {
			step[axis] = -1
			boundary := mins[axis] + float64(cell[axis])*half
			tMax[axis] = t0 + (boundary-axes[axis])/dirs[axis]
		}
		tDelta[axis] = half / math.Abs(dirs[axis])
	}

	current := t0
	for current <= t1 {
		next := math.Min(t1, math.Min(tMax[0], math.Min(tMax[1], tMax[2])))
		if next < current {
			next = current
		}
		childIndex := int32(cell[0] | (cell[1] << 1) | (cell[2] << 2))
		child := node.Children[childIndex]
		if child == noNode {
			tr.stats.EmptySkips++
		} else {
			childMin := Vec3{
				X: min.X + float64(cell[0])*half,
				Y: min.Y + float64(cell[1])*half,
				Z: min.Z + float64(cell[2])*half,
			}
			tr.walk(child, childMin, half, current, next)
		}
		if tr.hit || next >= t1 {
			return
		}

		eps := 1e-10 * math.Max(1, math.Abs(next))
		for axis := 0; axis < 3; axis++ {
			if tMax[axis] <= next+eps {
				cell[axis] += step[axis]
				tMax[axis] += tDelta[axis]
				if cell[axis] < 0 || cell[axis] > 1 {
					return
				}
			}
		}
		current = next
	}
}
