package main

import "testing"

func TestFallbackAvoidsEmptySlice(t *testing.T) {
	p := buildPyramid(generatePhantom(BaseDim), MaxLevel+1)
	s := NewChunkStream(p)
	cam := Camera{Center: Vec3{0.50, 0.50, 0.5664}, Zoom: 1.65}
	lit, total := 0, 0
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			u := 2*(float64(x)+0.5)/80 - 1
			v := 1 - 2*(float64(y)+0.5)/80
			pt := cam.Point(u, v)
			density, level := s.Sample(pt)
			if level < 0 {
				continue
			}
			total++
			if density > 0.08 {
				lit++
			}
		}
	}
	if total == 0 || lit*100/total < 20 {
		t.Fatalf("root-only fallback produced an empty-looking slice: %d/%d lit", lit, total)
	}
}

func TestCacheHitsAfterCameraMove(t *testing.T) {
	p := buildPyramid(generatePhantom(BaseDim), MaxLevel+1)
	s := NewChunkStream(p)
	cam1 := Camera{Center: Vec3{0.50, 0.50, 0.5664}, Zoom: 1.65}
	cam2 := Camera{Center: Vec3{0.585, 0.565, 0.5664}, Zoom: 1.65}

	if r := s.RequestView(cam1, 0); r.Hits != 0 {
		t.Fatalf("cold cache hits = %d, want 0", r.Hits)
	}
	keys := cam1.VisibleKeys(p, 0)
	s.LoadAllLevel(2)
	s.LoadAllLevel(1)
	s.LoadNearest(keys, cam1.Center, len(keys))
	if r := s.RequestView(cam1, 0); r.HitRate() != 1 {
		t.Fatalf("warm view hit rate = %.3f, want 1", r.HitRate())
	}

	moved := s.RequestView(cam2, 0)
	if moved.Hits == 0 || moved.Misses == 0 {
		t.Fatalf("moved camera should mix cache hits and misses: %+v", moved)
	}
	if moved.HitRate() < 0.4 {
		t.Fatalf("moved camera hit rate = %.3f, want >= 0.40", moved.HitRate())
	}
}
