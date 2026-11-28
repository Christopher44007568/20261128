package main

import "math"

type FogLayer struct {
	Density      float64
	ScaleHeight  float64
	BaseY        float64
	AmbientColor Color
	AmbientPower float64
}

type Atmosphere struct {
	Layers       []FogLayer
	MaxDistance  float64
	ScatterPower float64
}

func (layer FogLayer) densityAt(y float64) float64 {
	if layer.ScaleHeight < eps {
		return layer.Density
	}
	h := math.Max(0, y-layer.BaseY)
	return layer.Density * math.Exp(-h/layer.ScaleHeight)
}

func (layer FogLayer) opticalDepth(r Ray, t0, t1 float64) float64 {
	if t1 <= t0 {
		return 0
	}
	if layer.ScaleHeight < eps || math.Abs(r.Dir.Y) < 1e-9 {
		return layer.densityAt(r.At(t0).Y) * (t1 - t0)
	}

	dy := r.Dir.Y
	baseDensity := layer.Density
	integrateAbove := func(a, b float64) float64 {
		if b <= a {
			return 0
		}
		y0 := r.Origin.Y + dy*a
		y1 := r.Origin.Y + dy*b
		d0 := layer.densityAt(y0)
		d1 := layer.densityAt(y1)
		return (d0 - d1) * layer.ScaleHeight / dy
	}

	crossing := (layer.BaseY - r.Origin.Y) / dy
	if crossing > t0 && crossing < t1 {
		if dy > 0 {
			return baseDensity*(crossing-t0) + integrateAbove(crossing, t1)
		}
		return integrateAbove(t0, crossing) + baseDensity*(t1-crossing)
	}

	midY := r.At((t0 + t1) * 0.5).Y
	if midY < layer.BaseY {
		return baseDensity * (t1 - t0)
	}
	return integrateAbove(t0, t1)
}

func (a Atmosphere) densityAt(p Vec3) float64 {
	total := 0.0
	for _, layer := range a.Layers {
		total += layer.densityAt(p.Y)
	}
	return total
}

func (a Atmosphere) opticalDepth(r Ray, t0, t1 float64) float64 {
	if t1 <= t0 {
		return 0
	}
	total := 0.0
	for _, layer := range a.Layers {
		total += layer.opticalDepth(r, t0, t1)
	}
	return math.Max(0, total)
}

func (a Atmosphere) opticalDepthTo(r Ray, t float64) float64 {
	return a.opticalDepth(r, 0, t)
}

func pointLightFalloff(light PointLight, distSquared float64) float64 {
	radius := math.Max(0, light.Radius)
	return light.Intensity / (4 * math.Pi * (math.Max(0, distSquared) + radius*radius))
}

// AmbientFog returns the in-scattered layer color and the surface transmittance.
// Each layer's contribution comes from its closed-form optical depth.
func (a Atmosphere) AmbientFog(r Ray, tMax float64) (Color, float64) {
	if tMax <= eps {
		return Color{}, 1
	}
	tMax = math.Min(tMax, a.MaxDistance)
	totalTau := 0.0
	color := Color{}
	for _, layer := range a.Layers {
		tau := layer.opticalDepth(r, 0, tMax)
		totalTau += tau
		weight := 1 - math.Exp(-tau)
		color = color.Add(layer.AmbientColor.Scale(weight * layer.AmbientPower))
	}
	return color, math.Exp(-totalTau)
}

func (a Atmosphere) PointLightScatter(scene *Scene, r Ray, surfaceT float64) Color {
	if len(a.Layers) == 0 || len(scene.Lights) == 0 || surfaceT <= eps {
		return Color{}
	}
	limit := math.Min(surfaceT, a.MaxDistance)
	if limit <= eps {
		return Color{}
	}

	steps := 18
	if limit > 24 {
		steps = 34
	} else if limit > 12 {
		steps = 26
	}
	ds := limit / float64(steps)
	scattered := Color{}

	for i := 0; i < steps; i++ {
		t := (float64(i) + 0.5) * ds
		p := r.At(t)
		density := a.densityAt(p)
		if density < 1e-8 {
			continue
		}
		cameraTau := a.opticalDepthTo(r, t)
		cameraT := math.Exp(-cameraTau)
		if cameraT < 0.002 {
			continue
		}
		for _, light := range scene.Lights {
			delta := light.Position.Sub(p)
			distSquared := delta.LengthSquared()
			dist := math.Sqrt(distSquared)
			if dist < eps {
				continue
			}
			lightRay := Ray{Origin: p, Dir: delta.Scale(1 / dist)}
			lightT := math.Exp(-a.opticalDepth(lightRay, 0, dist))
			if lightT < 0.002 || scene.Blocked(p, light.Position) {
				continue
			}
			photon := pointLightFalloff(light, distSquared)
			weight := density * cameraT * lightT * photon * ds * a.ScatterPower
			scattered = scattered.Add(light.Color.Scale(weight))
		}
	}
	return scattered
}

func defaultAtmosphere() Atmosphere {
	return Atmosphere{
		MaxDistance:  34,
		ScatterPower: 0.56,
		Layers: []FogLayer{
			{
				Density: 0.155, ScaleHeight: 0.92, BaseY: 0,
				AmbientColor: Color{0.24, 0.205, 0.165}, AmbientPower: 0.66,
			},
			{
				Density: 0.026, ScaleHeight: 4.2, BaseY: 0,
				AmbientColor: Color{0.090, 0.135, 0.195}, AmbientPower: 0.95,
			},
		},
	}
}

func (a *Atmosphere) validate() {
	for i := range a.Layers {
		if a.Layers[i].ScaleHeight <= 0 {
			a.Layers[i].ScaleHeight = 1
		}
		if a.Layers[i].Density < 0 {
			a.Layers[i].Density = 0
		}
	}
	if a.MaxDistance <= 0 {
		a.MaxDistance = 34
	}
}
