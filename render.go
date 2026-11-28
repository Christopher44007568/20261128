package main

import (
	"math"
	"sort"
)

type Camera struct {
	Position Vec3
	Target   Vec3
	Up       Vec3
	FOV      float64
}

func DefaultCamera() Camera {
	return Camera{
		Position: V(1.72, 1.18, -1.32),
		Target:   V(0.5, 0.51, 0.5),
		Up:       V(0, 1, 0),
		FOV:      38,
	}
}

func (camera Camera) Ray(u, v, aspect float64) Ray {
	fore := camera.Target.Sub(camera.Position).Normalize()
	right := fore.Cross(camera.Up).Normalize()
	up := right.Cross(fore).Normalize()
	halfHeight := math.Tan(math.Pi * camera.FOV / 360)
	dir := fore.Add(right.Mul(u * halfHeight * aspect)).Add(up.Mul(v * halfHeight)).Normalize()
	return Ray{Origin: camera.Position, Dir: dir}
}

type RenderMode string

const (
	ModeSolid   RenderMode = "solid"
	ModeCutaway RenderMode = "cutaway"
	ModeHeatmap RenderMode = "heatmap"
)

type RenderStats struct {
	Rays          int     `json:"rays"`
	Hits          int     `json:"hits"`
	NodesVisited  int     `json:"nodesVisited"`
	BranchVisits  int     `json:"branchVisits"`
	LeafVisits    int     `json:"leafVisits"`
	EmptySkips    int     `json:"emptySkips"`
	BoundingTests int     `json:"boundingTests"`
	MinRayCost    int     `json:"minRayCost"`
	MaxRayCost    int     `json:"maxRayCost"`
	MeanRayCost   float64 `json:"meanRayCost"`
}

type RenderResult struct {
	Image *Image
	Stats RenderStats
}

func RenderImage(tree *Octree, camera Camera, width, height int, mode RenderMode) RenderResult {
	image := NewImage(width, height)
	stats := RenderStats{Rays: width * height, MinRayCost: math.MaxInt}
	if mode == ModeHeatmap {
		renderHeatmap(tree, camera, image, &stats)
		return RenderResult{Image: image, Stats: stats}
	}

	clip := ClipPlane{}
	if mode == ModeCutaway {
		clip = CutPlaneForScene()
	}
	for y := 0; y < height; y++ {
		v := 1 - 2*(float64(y)+0.5)/float64(height)
		aspect := float64(width) / float64(height)
		for x := 0; x < width; x++ {
			u := 2*(float64(x)+0.5)/float64(width) - 1
			ray := camera.Ray(u, v, aspect)
			trace := TraceRayFast(tree, ray, clip)
			addTraceStats(&stats, trace)
			if trace.Hit {
				stats.Hits++
				image.Set(x, y, scaleColor(shadeHit(trace.TraceHit, ray, false)))
			} else {
				image.Set(x, y, backgroundColor(u, v))
			}
		}
	}
	finishRayCostStats(&stats)
	return RenderResult{Image: image, Stats: stats}
}

func renderHeatmap(tree *Octree, camera Camera, image *Image, stats *RenderStats) {
	width, height := image.Width, image.Height
	costs := make([]int, width*height)
	hits := make([]bool, width*height)
	for y := 0; y < height; y++ {
		v := 1 - 2*(float64(y)+0.5)/float64(height)
		aspect := float64(width) / float64(height)
		for x := 0; x < width; x++ {
			u := 2*(float64(x)+0.5)/float64(width) - 1
			ray := camera.Ray(u, v, aspect)
			trace := TraceRayFast(tree, ray, ClipPlane{})
			addTraceStats(stats, trace)
			index := y*width + x
			costs[index] = trace.Stats.NodesVisited
			hits[index] = trace.Hit
			if trace.Hit {
				stats.Hits++
			}
		}
	}
	finishRayCostStats(stats)

	normalized := append([]int(nil), costs...)
	sort.Ints(normalized)
	low := normalized[len(normalized)*5/100]
	high := normalized[len(normalized)*95/100]
	if high <= low {
		high = low + 1
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			cost := costs[index]
			t := float64(cost-low) / float64(high-low)
			heat := heatColor(t)
			if hits[index] {
				image.Set(x, y, scaleColor(heat))
			} else if cost > 0 {
				base := V(0.018, 0.024, 0.040)
				image.Set(x, y, scaleColor(mixColor(base, heat, 0.20)))
			} else {
				image.Set(x, y, RGB{R: 3, G: 4, B: 7})
			}
		}
	}
}

func addTraceStats(stats *RenderStats, trace TraceResult) {
	stats.NodesVisited += trace.Stats.NodesVisited
	stats.BranchVisits += trace.Stats.BranchVisits
	stats.LeafVisits += trace.Stats.LeafVisits
	stats.EmptySkips += trace.Stats.EmptySkips
	stats.BoundingTests += trace.Stats.BoundingTests
	if trace.Stats.NodesVisited < stats.MinRayCost {
		stats.MinRayCost = trace.Stats.NodesVisited
	}
	if trace.Stats.NodesVisited > stats.MaxRayCost {
		stats.MaxRayCost = trace.Stats.NodesVisited
	}
}

func finishRayCostStats(stats *RenderStats) {
	if stats.Rays > 0 {
		stats.MeanRayCost = float64(stats.NodesVisited) / float64(stats.Rays)
	}
	if stats.MaxRayCost == 0 {
		stats.MinRayCost = 0
	}
}

func shadeHit(hit TraceHit, ray Ray, heat bool) Vec3 {
	normal := hit.Normal.Normalize()
	if normal.Length() < 0.5 {
		normal = V(0, 1, 0)
	}
	if normal.Dot(ray.Dir) > 0 {
		normal = normal.Mul(-1)
	}
	light := V(-0.35, 0.82, -0.46).Normalize()
	fill := V(0.55, 0.12, -0.82).Normalize()
	diffuse := math.Max(0, normal.Dot(light))
	ambient := 0.28 + math.Max(0, normal.Dot(fill))*0.16
	base := materialColor(hit.Material)
	color := base.Mul(ambient + diffuse*0.82)
	half := light.Add(ray.Dir).Normalize()
	highlight := math.Pow(math.Max(0, normal.Dot(half)), 36)
	color = color.Add(V(1, 0.92, 0.78).Mul(highlight * 0.22))
	depth := math.Min(1, hit.T/3.2)
	color = mixColor(color, V(0.025, 0.035, 0.055), depth*0.18)
	if heat {
		color = base
	}
	return color
}

func backgroundColor(u, v float64) RGB {
	top := V(0.016, 0.025, 0.050)
	bottom := V(0.055, 0.070, 0.090)
	t := (v + 1) * 0.5
	return scaleColor(mixColor(bottom, top, t))
}
