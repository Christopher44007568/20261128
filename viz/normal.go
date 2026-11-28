package viz

import (
	"container/heap"
	"errors"
	"math"
	"sort"

	"plyviz/ply"
)

type NormalErrorStats struct {
	Points                 int
	Estimated              int
	Skipped                int
	InvalidGeometry        int
	ZeroNormal             int
	InsufficientNeighbors  int
	DegenerateNeighborhood int
	MeanDegrees            float64
	WeightedMeanDegrees    float64
	P95Degrees             float64
	MaxDegrees             float64
}

type point3 [3]float64

// EstimateNormalErrors compares each supplied normal with a PCA normal fitted
// to its nearest neighbors. Normal orientation (n versus -n) is ignored.
func EstimateNormalErrors(cloud *ply.Cloud, neighbors int) ([]float64, []bool, NormalErrorStats, error) {
	var stats NormalErrorStats
	if err := validatePositionMapping(cloud.Mapping); err != nil {
		return nil, nil, stats, err
	}
	hasNormal, err := validateGroup(cloud.Mapping, "normal",
		ply.RoleNormalX, ply.RoleNormalY, ply.RoleNormalZ)
	if err != nil {
		return nil, nil, stats, err
	}
	if !hasNormal {
		return nil, nil, stats, errors.New("normal error map requires nx, ny, and nz")
	}
	if neighbors <= 0 {
		neighbors = 16
	}
	if neighbors < 3 {
		return nil, nil, stats, errors.New("normal estimation needs at least 3 neighbors")
	}
	if neighbors > 128 {
		return nil, nil, stats, errors.New("normal estimation supports at most 128 neighbors")
	}
	stats.Points = len(cloud.Vertices)

	points := make([]point3, 0, len(cloud.Vertices))
	pointIndices := make([]int, 0, len(cloud.Vertices))
	for i, v := range cloud.Vertices {
		if validPoint(v) {
			points = append(points, point3{v.X, v.Y, v.Z})
			pointIndices = append(pointIndices, i)
		} else {
			stats.InvalidGeometry++
		}
	}
	if len(points) == 0 {
		stats.Skipped = stats.Points
		return nil, nil, stats, errors.New("normal estimation needs finite XYZ vertices")
	}

	treeIDs := make([]int, len(points))
	for i := range treeIDs {
		treeIDs[i] = i
	}
	tree := buildKDTree(points, treeIDs)
	errorsDeg := make([]float64, len(cloud.Vertices))
	valid := make([]bool, len(cloud.Vertices))
	values := make([]float64, 0, len(cloud.Vertices))
	var weightedSum, weightSum float64

	cloudIndexToPointIndex := make([]int, len(cloud.Vertices))
	for i := range cloudIndexToPointIndex {
		cloudIndexToPointIndex[i] = -1
	}
	for pointIndex, cloudIndex := range pointIndices {
		cloudIndexToPointIndex[cloudIndex] = pointIndex
	}

	for cloudIndex, v := range cloud.Vertices {
		pointIndex := cloudIndexToPointIndex[cloudIndex]
		if pointIndex < 0 {
			stats.Skipped++
			continue
		}
		nx, ny, nz := v.NX, v.NY, v.NZ
		nlen := math.Sqrt(nx*nx + ny*ny + nz*nz)
		if !isFinite(nlen) || nlen < 1e-12 {
			stats.ZeroNormal++
			stats.Skipped++
			continue
		}
		nx, ny, nz = nx/nlen, ny/nlen, nz/nlen
		ns := tree.nearest(points[pointIndex], neighbors)
		if len(ns) < 3 {
			stats.InsufficientNeighbors++
			stats.Skipped++
			continue
		}
		local, ok := pcaNormal(points, ns)
		if !ok {
			stats.DegenerateNeighborhood++
			stats.Skipped++
			continue
		}
		dot := math.Abs(nx*local[0] + ny*local[1] + nz*local[2])
		if dot > 1 {
			dot = 1
		}
		angle := math.Acos(dot) * 180 / math.Pi
		errorsDeg[cloudIndex] = angle
		valid[cloudIndex] = true
		values = append(values, angle)
		stats.Estimated++
		weight := v.Confidence
		if !v.HasConfidence {
			weight = 1
		}
		weightedSum += angle * weight
		weightSum += weight
	}

	if stats.Estimated == 0 {
		return errorsDeg, valid, stats, nil
	}
	sort.Float64s(values)
	var sum float64
	for _, value := range values {
		sum += value
	}
	stats.MeanDegrees = sum / float64(len(values))
	if weightSum > 0 {
		stats.WeightedMeanDegrees = weightedSum / weightSum
	} else {
		stats.WeightedMeanDegrees = stats.MeanDegrees
	}
	stats.MaxDegrees = values[len(values)-1]
	p95Index := int(math.Ceil(0.95*float64(len(values)))) - 1
	if p95Index < 0 {
		p95Index = 0
	}
	stats.P95Degrees = values[p95Index]
	return errorsDeg, valid, stats, nil
}

type kdNode struct {
	pointIndex int
	axis       int
	left       *kdNode
	right      *kdNode
}

type kdTree struct {
	points []point3
	root   *kdNode
}

func buildKDTree(points []point3, ids []int) *kdTree {
	return &kdTree{points: points, root: buildKDNode(points, ids)}
}

func buildKDNode(points []point3, ids []int) *kdNode {
	if len(ids) == 0 {
		return nil
	}
	axis := widestAxis(points, ids)
	sort.Slice(ids, func(i, j int) bool {
		a, b := points[ids[i]][axis], points[ids[j]][axis]
		if a == b {
			return ids[i] < ids[j]
		}
		return a < b
	})
	mid := len(ids) / 2
	return &kdNode{
		pointIndex: ids[mid],
		axis:       axis,
		left:       buildKDNode(points, ids[:mid]),
		right:      buildKDNode(points, ids[mid+1:]),
	}
}

func widestAxis(points []point3, ids []int) int {
	minVals := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	maxVals := [3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, id := range ids {
		for axis := 0; axis < 3; axis++ {
			minVals[axis] = math.Min(minVals[axis], points[id][axis])
			maxVals[axis] = math.Max(maxVals[axis], points[id][axis])
		}
	}
	axis := 0
	width := maxVals[0] - minVals[0]
	for i := 1; i < 3; i++ {
		if w := maxVals[i] - minVals[i]; w > width {
			axis, width = i, w
		}
	}
	return axis
}

type neighbor struct {
	pointIndex int
	distance2  float64
}

type maxHeap []neighbor

func (h maxHeap) Len() int           { return len(h) }
func (h maxHeap) Less(i, j int) bool { return h[i].distance2 > h[j].distance2 }
func (h maxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *maxHeap) Push(x any)        { *h = append(*h, x.(neighbor)) }
func (h *maxHeap) Pop() any {
	old := *h
	last := old[len(old)-1]
	*h = old[:len(old)-1]
	return last
}

func (tree *kdTree) nearest(query point3, k int) []neighbor {
	h := make(maxHeap, 0, k)
	var search func(*kdNode)
	search = func(node *kdNode) {
		if node == nil {
			return
		}
		point := tree.points[node.pointIndex]
		distance2 := squaredDistance(query, point)
		if len(h) < k {
			heap.Push(&h, neighbor{pointIndex: node.pointIndex, distance2: distance2})
		} else if distance2 < h[0].distance2 {
			heap.Pop(&h)
			heap.Push(&h, neighbor{pointIndex: node.pointIndex, distance2: distance2})
		}

		diff := query[node.axis] - point[node.axis]
		var near, far *kdNode
		if diff < 0 {
			near, far = node.left, node.right
		} else {
			near, far = node.right, node.left
		}
		search(near)
		worst := math.Inf(1)
		if len(h) == k {
			worst = h[0].distance2
		}
		if diff*diff <= worst {
			search(far)
		}
	}
	search(tree.root)
	result := make([]neighbor, len(h))
	copy(result, h)
	return result
}

func squaredDistance(a, b point3) float64 {
	dx, dy, dz := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return dx*dx + dy*dy + dz*dz
}
