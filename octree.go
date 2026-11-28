package main

import "math"

const noNode int32 = -1

type NodeKind uint8

const (
	NodeEmpty NodeKind = iota
	NodeLeaf
	NodeBranch
)

type Material struct {
	R uint8
	G uint8
	B uint8
}

type Node struct {
	Kind     NodeKind
	Children [8]int32
	Material Material
}

type Octree struct {
	Bounds     Box
	Depth      int
	Resolution int
	Nodes      []Node
	Root       int32
}

func BuildOctree(depth int, bounds Box, occupied func(int, int, int) bool, material func(int, int, int) Material) *Octree {
	if depth < 0 {
		depth = 0
	}
	if depth > 10 {
		depth = 10
	}
	resolution := 1 << depth
	if occupied == nil {
		occupied = func(int, int, int) bool { return false }
	}
	if material == nil {
		material = func(int, int, int) Material { return Material{R: 200, G: 200, B: 200} }
	}
	builder := octreeBuilder{
		depth:      depth,
		resolution: resolution,
		bounds:     bounds,
		occupied:   occupied,
		material:   material,
	}
	root := builder.build(0, 0, 0, resolution)
	out := &Octree{
		Bounds:     bounds,
		Depth:      depth,
		Resolution: resolution,
		Nodes:      builder.nodes,
		Root:       root,
	}
	if root == noNode {
		out.Nodes = nil
	}
	return out
}

type octreeBuilder struct {
	depth      int
	resolution int
	bounds     Box
	occupied   func(int, int, int) bool
	material   func(int, int, int) Material
	nodes      []Node
}

func (b *octreeBuilder) build(x, y, z, side int) int32 {
	if side == 1 {
		if !b.occupied(x, y, z) {
			return noNode
		}
		index := int32(len(b.nodes))
		b.nodes = append(b.nodes, Node{
			Kind:     NodeLeaf,
			Children: [8]int32{noNode, noNode, noNode, noNode, noNode, noNode, noNode, noNode},
			Material: b.material(x, y, z),
		})
		return index
	}

	half := side / 2
	var children [8]int32
	for i := range children {
		dx := (i & 1) * half
		dy := ((i >> 1) & 1) * half
		dz := ((i >> 2) & 1) * half
		children[i] = b.build(x+dx, y+dy, z+dz, half)
	}

	if first, ok := mergeableChildren(b.nodes, children); ok {
		index := int32(len(b.nodes))
		b.nodes = append(b.nodes, Node{
			Kind:     NodeLeaf,
			Children: [8]int32{noNode, noNode, noNode, noNode, noNode, noNode, noNode, noNode},
			Material: first,
		})
		return index
	}

	for _, child := range children {
		if child != noNode {
			index := int32(len(b.nodes))
			b.nodes = append(b.nodes, Node{
				Kind:     NodeBranch,
				Children: children,
				Material: Material{},
			})
			return index
		}
	}
	return noNode
}

func mergeableChildren(nodes []Node, children [8]int32) (Material, bool) {
	if len(children) == 0 || children[0] == noNode {
		return Material{}, false
	}
	first := nodes[children[0]]
	if first.Kind != NodeLeaf {
		return Material{}, false
	}
	for i := 1; i < len(children); i++ {
		if children[i] == noNode {
			return Material{}, false
		}
		node := nodes[children[i]]
		if node.Kind != NodeLeaf || node.Material != first.Material {
			return Material{}, false
		}
	}
	return first.Material, true
}

func (o *Octree) NodeBounds(index int32) Box {
	if index == noNode || int(index) < 0 || int(index) >= len(o.Nodes) {
		return Box{}
	}
	var found Box
	ok := false
	var visit func(int32, Vec3, float64)
	visit = func(current int32, min Vec3, size float64) {
		if current == noNode || ok {
			return
		}
		if current == index {
			found = Box{Min: min, Max: min.Add(V(size, size, size))}
			ok = true
			return
		}
		entry := o.Nodes[current]
		if entry.Kind != NodeBranch {
			return
		}
		half := size * 0.5
		for i := 0; i < 8; i++ {
			childMin := Vec3{
				X: min.X + float64(i&1)*half,
				Y: min.Y + float64((i>>1)&1)*half,
				Z: min.Z + float64((i>>2)&1)*half,
			}
			visit(entry.Children[i], childMin, half)
		}
	}
	visit(o.Root, o.Bounds.Min, o.Bounds.Size().X)
	return found
}

func (o *Octree) BoxForPath(path [3]int, size int) Box {
	extent := o.Bounds.Size()
	cell := extent.Mul(1 / float64(o.Resolution))
	min := Vec3{
		X: o.Bounds.Min.X + cell.X*float64(path[0]),
		Y: o.Bounds.Min.Y + cell.Y*float64(path[1]),
		Z: o.Bounds.Min.Z + cell.Z*float64(path[2]),
	}
	return Box{
		Min: min,
		Max: min.Add(cell.Mul(float64(size))),
	}
}

func (o *Octree) Occupied(p Vec3) bool {
	if o.Root == noNode || !o.Bounds.Contains(p) {
		return false
	}
	extent := o.Bounds.Size()
	cell := 1 / float64(o.Resolution)
	x := int(math.Floor((p.X - o.Bounds.Min.X) / (extent.X * cell)))
	y := int(math.Floor((p.Y - o.Bounds.Min.Y) / (extent.Y * cell)))
	z := int(math.Floor((p.Z - o.Bounds.Min.Z) / (extent.Z * cell)))
	if x < 0 || y < 0 || z < 0 || x >= o.Resolution || y >= o.Resolution || z >= o.Resolution {
		return false
	}
	index := o.Root
	side := o.Resolution
	minX, minY, minZ := 0, 0, 0
	for side > 1 {
		node := o.Nodes[index]
		if node.Kind == NodeLeaf {
			return true
		}
		if node.Kind != NodeBranch {
			return false
		}
		half := side / 2
		bitX, bitY, bitZ := 0, 0, 0
		if x >= minX+half {
			bitX = 1
			minX += half
		}
		if y >= minY+half {
			bitY = 1
			minY += half
		}
		if z >= minZ+half {
			bitZ = 1
			minZ += half
		}
		index = node.Children[bitX|(bitY<<1)|(bitZ<<2)]
		if index == noNode {
			return false
		}
		side = half
	}
	return o.Nodes[index].Kind == NodeLeaf
}

func (o *Octree) LiveStats() (nodes, branches, leaves int) {
	if o == nil || o.Root == noNode {
		return 0, 0, 0
	}
	var visit func(int32)
	visit = func(index int32) {
		if index == noNode {
			return
		}
		entry := o.Nodes[index]
		nodes++
		if entry.Kind == NodeLeaf {
			leaves++
			return
		}
		if entry.Kind == NodeBranch {
			branches++
			for _, child := range entry.Children {
				visit(child)
			}
		}
	}
	visit(o.Root)
	return nodes, branches, leaves
}
