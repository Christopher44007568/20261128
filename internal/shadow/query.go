package shadow

import (
	"math"

	"shadowbias/internal/m3"
)

type BiasConfig struct {
	Name          string
	Constant      float64
	Slope         float64
	Normal        float64
	ReceiverPlane bool
}

type Sample struct {
	Shadowed       bool
	ReceiverObject int
	BlockerObject  int
	ReceiverDepth  float64
	BlockerDepth   float64
	DepthBias      float64
	SlopeTan       float64
	TapsCompared   int
}

func (d *DepthMap) Query(light Light, p, n m3.Vec, object int, cfg BiasConfig) Sample {
	s := Sample{ReceiverObject: object, BlockerObject: -1}
	nDotL := n.Dot(light.TowardLight)
	s.SlopeTan = 0
	if nDotL > 1e-6 {
		s.SlopeTan = math.Sqrt(math.Max(0, 1-nDotL*nDotL)) / nDotL
	}
	texelWorld := math.Max(d.DU, d.DV)
	s.DepthBias = cfg.Constant + cfg.Slope*texelWorld*s.SlopeTan
	if nDotL <= 1e-6 {
		s.Shadowed = true
		return s
	}

	biased := p.Add(n.Mul(math.Max(0, cfg.Normal)))
	u, v := biased.Dot(d.Basis.u), biased.Dot(d.Basis.v)
	depth := biased.Dot(d.Basis.dir)
	s.ReceiverDepth = depth

	if cfg.ReceiverPlane {
		return d.queryReceiverPlane(u, v, depth, p, n, s)
	}
	fx := (u-d.MinU)/d.DU - 0.5
	fy := (v-d.MinV)/d.DV - 0.5
	x, y := int(math.Round(fx)), int(math.Round(fy))
	if x < 0 || y < 0 || x >= d.Width || y >= d.Height {
		return s
	}
	idx := y*d.Width + x
	s.TapsCompared = 1
	if math.IsInf(d.Depth[idx], 1) {
		return s
	}
	s.BlockerDepth = d.Depth[idx]
	if s.BlockerDepth+s.DepthBias < s.ReceiverDepth {
		s.Shadowed = true
		s.BlockerObject = d.Object[idx]
	}
	return s
}

func (d *DepthMap) queryReceiverPlane(u, v, depth float64, p, n m3.Vec, s Sample) Sample {
	nDotDir := n.Dot(d.Basis.dir)
	if math.Abs(nDotDir) < 1e-5 {
		return s
	}
	dddu := -n.Dot(d.Basis.u) / nDotDir
	dddv := -n.Dot(d.Basis.v) / nDotDir
	fx := (u-d.MinU)/d.DU - 0.5
	fy := (v-d.MinV)/d.DV - 0.5
	x0, y0 := int(math.Floor(fx)), int(math.Floor(fy))
	bestBlocker := math.Inf(1)
	for oy := 0; oy <= 1; oy++ {
		for ox := 0; ox <= 1; ox++ {
			x, y := x0+ox, y0+oy
			if x < 0 || y < 0 || x >= d.Width || y >= d.Height {
				continue
			}
			idx := y*d.Width + x
			occ := d.Depth[idx]
			if math.IsInf(occ, 1) {
				continue
			}
			s.TapsCompared++
			tu, tv := d.texelU(x), d.texelV(y)
			recvPlane := depth + (tu-u)*dddu + (tv-v)*dddv
			if occ+s.DepthBias < recvPlane {
				s.Shadowed = true
				if occ < bestBlocker {
					bestBlocker = occ
					s.BlockerObject = d.Object[idx]
				}
			}
		}
	}
	if s.Shadowed {
		s.BlockerDepth = bestBlocker
	}
	return s
}
