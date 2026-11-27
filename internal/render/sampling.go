package render

import (
	"math"
	"math/rand"
)

type V2 struct {
	X, Y float64
}

// PoissonDisk builds a deterministic blue-noise-style unit-disk kernel with
// best-candidate sampling. The center point is retained for contact queries.
func PoissonDisk(count int, seed int64) []V2 {
	if count < 1 {
		return nil
	}
	rng := rand.New(rand.NewSource(seed))
	points := make([]V2, 0, count)
	points = append(points, V2{})
	for len(points) < count {
		best := V2{}
		bestDist := -1.0
		for candidate := 0; candidate < 32; candidate++ {
			r := math.Sqrt(rng.Float64())
			a := rng.Float64() * 2 * math.Pi
			p := V2{r * math.Cos(a), r * math.Sin(a)}
			nearest := math.Inf(1)
			for _, q := range points {
				d := (p.X-q.X)*(p.X-q.X) + (p.Y-q.Y)*(p.Y-q.Y)
				if d < nearest {
					nearest = d
				}
			}
			if nearest > bestDist {
				best, bestDist = p, nearest
			}
		}
		points = append(points, best)
	}
	return points
}

var (
	blockerKernel = PoissonDisk(32, 0x51ad10c)
	filterKernel  = PoissonDisk(64, 0x0ddba11)
)

func rotateSample(p V2, angle float64) V2 {
	c, s := math.Cos(angle), math.Sin(angle)
	return V2{p.X*c - p.Y*s, p.X*s + p.Y*c}
}

func hash32(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	x ^= x >> 16
	return x
}

func sampleAngle(seed uint32) float64 {
	return float64(hash32(seed)) * (2 * math.Pi / 4294967296.0)
}

type ShadowMode int

const (
	HardShadow ShadowMode = iota
	PCSSShadow
)

type ShadowSettings struct {
	Mode            ShadowMode
	LightRadius     float64
	Bias            float64
	NormalOffset    float64
	ContactDepth    float64
	MinFilterTexels float64
	MaxPenumbra     float64
	FrameSeed       uint32
}

func DefaultShadowSettings(mode ShadowMode) ShadowSettings {
	return ShadowSettings{
		Mode:            mode,
		LightRadius:     3.2,
		Bias:            0.018,
		NormalOffset:    0.025,
		ContactDepth:    0.11,
		MinFilterTexels: 1.15,
		MaxPenumbra:     3.0,
	}
}

// Visibility evaluates the direct light visibility at a shaded point.
// pixelSeed changes the Poisson rotation independently at every pixel.
func (s *ShadowMap) Visibility(scene Scene, p, normal V3, cfg ShadowSettings, pixelSeed uint32) float64 {
	q := p.Add(normal.Mul(cfg.NormalOffset))
	if cfg.Mode == HardShadow {
		return analyticVisibility(scene, q)
	}
	u, v, receiverDepth := s.Project(q)
	if u < 0 || u >= 1 || v < 0 || v >= 1 {
		return 1
	}
	return s.pcssVisibilityAt(scene, q, u, v, receiverDepth, cfg, pixelSeed)
}

func analyticVisibility(scene Scene, q V3) float64 {
	if scene.Occluded(q, scene.LightDir.Mul(-1)) {
		return 0
	}
	return 1
}

func (s *ShadowMap) pcssVisibilityAt(scene Scene, q V3, u, v, receiverDepth float64, cfg ShadowSettings, pixelSeed uint32) float64 {
	minDepth := s.minDepth
	if math.IsInf(minDepth, 1) {
		return 1
	}
	maxPen := PenumbraWorld(receiverDepth, minDepth, cfg.LightRadius)
	searchUV := maxPen / s.Extent
	searchUV = clamp(searchUV, 1/s.Extent, cfg.MaxPenumbra/s.Extent)
	blockerAngle := sampleAngle(pixelSeed ^ 0x68bc21eb)
	blockerDepth, blockers := s.blockerSearch(u, v, receiverDepth, searchUV, blockerAngle, cfg.Bias)
	if blockers == 0 {
		return 1
	}
	separation := receiverDepth - blockerDepth
	if separation <= cfg.ContactDepth {
		return analyticVisibility(scene, q)
	}

	penumbra := PenumbraWorld(receiverDepth, blockerDepth, cfg.LightRadius)
	penumbra = clamp(penumbra, 0, cfg.MaxPenumbra)
	radiusUV := math.Max(penumbra/s.Extent, cfg.MinFilterTexels/float64(s.Res))
	filterAngle := sampleAngle(pixelSeed ^ 0x7f4a7c15)
	return s.poissonPCF(u, v, receiverDepth, radiusUV, filterAngle, cfg.Bias)
}

func (s *ShadowMap) blockerSearch(u, v, receiverDepth, radiusUV, angle, bias float64) (float64, int) {
	sum := 0.0
	count := 0
	for _, base := range blockerKernel {
		p := rotateSample(base, angle)
		d := s.DepthAt(u+p.X*radiusUV, v+p.Y*radiusUV)
		if d < receiverDepth-bias {
			sum += d
			count++
		}
	}
	if count == 0 {
		return 0, 0
	}
	return sum / float64(count), count
}

func (s *ShadowMap) poissonPCF(u, v, receiverDepth, radiusUV, angle, bias float64) float64 {
	covered := 0
	for _, base := range filterKernel {
		p := rotateSample(base, angle)
		if s.DepthAt(u+p.X*radiusUV, v+p.Y*radiusUV) < receiverDepth-bias {
			covered++
		}
	}
	return 1 - float64(covered)/float64(len(filterKernel))
}
