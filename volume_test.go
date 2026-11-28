package main

import (
	"math"
	"testing"
)

func TestPyramidPreservesDensity(t *testing.T) {
	base := generatePhantom(BaseDim)
	p := buildPyramid(base, MaxLevel+1)
	baseMean := volumeMean(base)
	for level := 1; level <= MaxLevel; level++ {
		mean := volumeMean(p.Levels[level])
		if math.Abs(mean-baseMean) > 1e-5 {
			t.Fatalf("level %d mean %.8f differs from base %.8f", level, mean, baseMean)
		}
	}
}

func TestChunkHaloMatchesFullField(t *testing.T) {
	base := syntheticWaveVolume(BaseDim)
	p := buildPyramid(base, MaxLevel+1)
	s := NewChunkStream(p)
	s.LoadAllLevel(0)

	points := []Vec3{
		{0.2510, 0.5000, 0.5664},
		{0.5000, 0.5000, 0.5664},
		{0.7480, 0.5000, 0.5664},
		{0.5039, 0.5039, 0.5664},
	}
	for _, point := range points {
		got, level := s.Sample(point)
		want := sampleVolume(p.Levels[0], point)
		if level != 0 {
			t.Fatalf("point %v resolved to L%d, want L0", point, level)
		}
		if math.Abs(got-want) > 2e-5 {
			t.Fatalf("point %v sample %.7f, full field %.7f", point, got, want)
		}
	}
}

func TestLODSeamDoesNotStep(t *testing.T) {
	base := syntheticWaveVolume(BaseDim)
	p := buildPyramid(base, MaxLevel+1)
	s := NewChunkStream(p)
	s.LoadAllLevel(2)
	s.LoadAllLevel(1)
	s.Load(ChunkKey{Level: 0, X: 3, Y: 4, Z: 4})

	const n = 2000
	x0, x1 := 0.4890, 0.5139
	prev, _ := s.Sample(Vec3{x0, 0.5664, 0.5664})
	maxStep := 0.0
	seenFine, seenCoarse := false, false
	for i := 1; i <= n; i++ {
		x := x0 + (x1-x0)*float64(i)/n
		v, level := s.Sample(Vec3{x, 0.5664, 0.5664})
		maxStep = math.Max(maxStep, math.Abs(v-prev))
		seenFine = seenFine || level == 0
		seenCoarse = seenCoarse || level > 0
		prev = v
	}
	if !seenFine || !seenCoarse {
		t.Fatalf("test line did not cross LOD transition: fine=%v coarse=%v", seenFine, seenCoarse)
	}
	if maxStep > 0.08 {
		t.Fatalf("density step across LOD seam is %.4f, want <= 0.08", maxStep)
	}
}

func syntheticWaveVolume(size int) *Volume {
	v := newVolume([3]int{size, size, size})
	for z := 0; z < size; z++ {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				fx := (float64(x) + 0.5) / float64(size)
				fy := (float64(y) + 0.5) / float64(size)
				fz := (float64(z) + 0.5) / float64(size)
				d := 0.48 + 0.38*math.Sin(fx*2*math.Pi*40)
				d += 0.05 * math.Sin(fy*2*math.Pi*13) * math.Sin(fz*2*math.Pi*11)
				v.Data[v.index(x, y, z)] = float32(clamp01(d))
			}
		}
	}
	return v
}

func sampleVolume(v *Volume, p Vec3) float64 {
	q := [3]float64{
		p[0]*float64(v.Dims[0]) - 0.5,
		p[1]*float64(v.Dims[1]) - 0.5,
		p[2]*float64(v.Dims[2]) - 0.5,
	}
	for i := range q {
		q[i] = math.Max(0, math.Min(float64(v.Dims[i]-1), q[i]))
	}
	x0 := int(math.Floor(q[0]))
	y0 := int(math.Floor(q[1]))
	z0 := int(math.Floor(q[2]))
	fx, fy, fz := q[0]-float64(x0), q[1]-float64(y0), q[2]-float64(z0)
	a := mix(v.atClamped(x0, y0, z0), v.atClamped(x0+1, y0, z0), fx)
	b := mix(v.atClamped(x0, y0+1, z0), v.atClamped(x0+1, y0+1, z0), fx)
	c := mix(v.atClamped(x0, y0, z0+1), v.atClamped(x0+1, y0, z0+1), fx)
	d := mix(v.atClamped(x0, y0+1, z0+1), v.atClamped(x0+1, y0+1, z0+1), fx)
	return mix(mix(a, b, fy), mix(c, d, fy), fz)
}

func volumeMean(v *Volume) float64 {
	sum := 0.0
	for _, x := range v.Data {
		sum += float64(x)
	}
	return sum / float64(len(v.Data))
}
