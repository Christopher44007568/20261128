package main

import (
	"math"
	"sort"
)

// Volume 是一个均匀密度球体体积对象。
// Color 为自发光颜色（单位密度），Density 为消光系数 sigma。
type Volume struct {
	Name    string
	Layer   int
	Center  Vec3
	Radius  float64
	Density float64
	Color   Vec3
}

// Intersect 返回射线与球的进入/离开参数 t。
func (v Volume) Intersect(ro, rd Vec3) (t0, t1 float64, ok bool) {
	oc := ro.Sub(v.Center)
	b := oc.Dot(rd)
	c := oc.Dot(oc) - v.Radius*v.Radius
	disc := b*b - c
	if disc <= 0 {
		return 0, 0, false
	}
	s := math.Sqrt(disc)
	t0, t1 = -b-s, -b+s
	if t1 <= 0 {
		return 0, 0, false
	}
	if t0 < 0 {
		t0 = 0
	}
	return t0, t1, true
}

// Segment 是射线上"活跃体积集合"保持不变的一段。
type Segment struct {
	T0, T1 float64
	Active []int // 该段内活跃的体积层号（升序）
}

// buildSegments 实现多体积采样排序：
// 收集所有体积的进入/离开事件，按 t 归并排序，
// 把射线切成若干活跃集合恒定的段，供共享积分一次性走过。
func buildSegments(ro, rd Vec3, vols []Volume, tMax float64) []Segment {
	type event struct {
		t     float64
		layer int
		enter bool
	}
	var evs []event
	for i := range vols {
		t0, t1, ok := vols[i].Intersect(ro, rd)
		if !ok || t0 >= tMax {
			continue
		}
		if t1 > tMax {
			t1 = tMax
		}
		evs = append(evs, event{t0, i, true}, event{t1, i, false})
	}
	if len(evs) == 0 {
		return nil
	}
	sort.Slice(evs, func(i, j int) bool {
		if evs[i].t != evs[j].t {
			return evs[i].t < evs[j].t
		}
		return evs[i].enter && !evs[j].enter
	})

	active := map[int]bool{}
	var segs []Segment
	prev := -1.0
	for _, e := range evs {
		if prev >= 0 && e.t > prev && len(active) > 0 {
			seg := Segment{T0: prev, T1: e.t}
			for l := range active {
				seg.Active = append(seg.Active, l)
			}
			sort.Ints(seg.Active)
			segs = append(segs, seg)
		}
		if e.enter {
			active[e.layer] = true
		} else {
			delete(active, e.layer)
		}
		prev = e.t
	}
	return segs
}

// makeScene 构造三个两两重叠的体积，层号即切片下标。
func makeScene() []Volume {
	return []Volume{
		{Name: "A", Layer: 0, Center: V(-0.7, -0.25, 0.4), Radius: 1.2,
			Density: 1.6, Color: V(1.0, 0.16, 0.10)},
		{Name: "B", Layer: 1, Center: V(0.7, 0.05, -0.4), Radius: 1.2,
			Density: 1.4, Color: V(0.10, 0.85, 0.25)},
		{Name: "C", Layer: 2, Center: V(0.0, 0.95, 0.0), Radius: 0.95,
			Density: 1.1, Color: V(0.20, 0.35, 1.0)},
	}
}
