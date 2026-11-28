package main

import (
	"math"
	"sort"
)

type AABB struct {
	Min, Max Vec3
}

func emptyBox() AABB {
	inf := math.Inf(1)
	return AABB{Min: V(inf, inf, inf), Max: V(-inf, -inf, -inf)}
}

func (b AABB) union(o AABB) AABB {
	return AABB{
		Min: V(math.Min(b.Min.X, o.Min.X), math.Min(b.Min.Y, o.Min.Y), math.Min(b.Min.Z, o.Min.Z)),
		Max: V(math.Max(b.Max.X, o.Max.X), math.Max(b.Max.Y, o.Max.Y), math.Max(b.Max.Z, o.Max.Z)),
	}
}

func segmentBox(s Segment) AABB {
	r := math.Max(s.R0, s.R1)
	return AABB{
		Min: V(math.Min(s.A.X, s.B.X)-r, math.Min(s.A.Y, s.B.Y)-r, math.Min(s.A.Z, s.B.Z)-r),
		Max: V(math.Max(s.A.X, s.B.X)+r, math.Max(s.A.Y, s.B.Y)+r, math.Max(s.A.Z, s.B.Z)+r),
	}
}

// dist is the minimum distance bound: a conservative lower bound on
// the distance from p to anything inside the box. The tracer uses
// these bounds to prune subtrees and to take large safe steps
// through empty space.
func (b AABB) dist(p Vec3) float64 {
	dx := math.Max(math.Max(b.Min.X-p.X, 0), p.X-b.Max.X)
	dy := math.Max(math.Max(b.Min.Y-p.Y, 0), p.Y-b.Max.Y)
	dz := math.Max(math.Max(b.Min.Z-p.Z, 0), p.Z-b.Max.Z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

const bvhLeafSize = 4

type bvhNode struct {
	box          AABB
	left, right  int // child node indices, -1 for leaves
	start, count int // segment range in order[] for leaves
}

// BVH accelerates distance queries hierarchically: internal nodes
// only refine the distance bound, leaves evaluate exact SDFs.
type BVH struct {
	segs  []Segment
	order []int
	nodes []bvhNode
}

func BuildBVH(segs []Segment) *BVH {
	b := &BVH{segs: segs, order: make([]int, len(segs))}
	for i := range b.order {
		b.order[i] = i
	}
	if len(segs) > 0 {
		b.build(0, len(segs))
	}
	return b
}

func (b *BVH) build(start, end int) int {
	box := emptyBox()
	for _, idx := range b.order[start:end] {
		box = box.union(segmentBox(b.segs[idx]))
	}
	idx := len(b.nodes)
	b.nodes = append(b.nodes, bvhNode{box: box, left: -1, right: -1})

	if end-start <= bvhLeafSize {
		b.nodes[idx].start = start
		b.nodes[idx].count = end - start
		return idx
	}
	ext := box.Max.Sub(box.Min)
	axis := 0
	if ext.Y > ext.X && ext.Y >= ext.Z {
		axis = 1
	} else if ext.Z > ext.X && ext.Z >= ext.Y {
		axis = 2
	}
	center := func(i int) float64 {
		sb := segmentBox(b.segs[b.order[i]])
		c := sb.Min.Add(sb.Max).Mul(0.5)
		switch axis {
		case 0:
			return c.X
		case 1:
			return c.Y
		default:
			return c.Z
		}
	}
	sub := b.order[start:end]
	sort.Slice(sub, func(i, j int) bool { return center(start+i) < center(start+j) })
	mid := start + (end-start)/2
	left := b.build(start, mid)
	right := b.build(mid, end)
	b.nodes[idx].left = left
	b.nodes[idx].right = right
	return idx
}

// Dist returns the exact distance to the tree, using node-level
// minimum distance bounds to skip subtrees that cannot improve the
// current best value.
func (b *BVH) Dist(p Vec3) float64 {
	if len(b.nodes) == 0 {
		return math.Inf(1)
	}
	best := math.Inf(1)
	var stack [64]int
	sp := 0
	stack[sp] = 0
	sp++
	for sp > 0 {
		sp--
		n := &b.nodes[stack[sp]]
		if n.box.dist(p) > best {
			continue
		}
		if n.left < 0 {
			for i := n.start; i < n.start+n.count; i++ {
				if d := b.segs[b.order[i]].Dist(p); d < best {
					best = d
				}
			}
		} else {
			stack[sp] = n.left
			sp++
			stack[sp] = n.right
			sp++
		}
	}
	return best
}

func (b *BVH) Bounds() AABB {
	if len(b.nodes) == 0 {
		return emptyBox()
	}
	return b.nodes[0].box
}
