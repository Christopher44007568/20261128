package taa

import (
	"math"

	"taa/internal/mathutil"
	"taa/internal/renderer"
)

func (r *Resolver) clampToNeighborhood(
	current renderer.Buffer,
	x, y int,
	history mathutil.Vec3,
) mathutil.Vec3 {
	var colorMin, colorMax mathutil.Vec3
	var sum, sumSq YCoCg
	count := 0.0
	first := true

	for oy := -1; oy <= 1; oy++ {
		sy := min(max(y+oy, 0), r.Height-1)
		for ox := -1; ox <= 1; ox++ {
			sx := min(max(x+ox, 0), r.Width-1)
			sample := current.Color[sy*r.Width+sx]
			if first {
				colorMin, colorMax = sample, sample
				first = false
			} else {
				colorMin = mathutil.V3(
					math.Min(colorMin.X, sample.X),
					math.Min(colorMin.Y, sample.Y),
					math.Min(colorMin.Z, sample.Z),
				)
				colorMax = mathutil.V3(
					math.Max(colorMax.X, sample.X),
					math.Max(colorMax.Y, sample.Y),
					math.Max(colorMax.Z, sample.Z),
				)
			}
			yCoCg := toYCoCg(sample)
			sum.Y += yCoCg.Y
			sum.Co += yCoCg.Co
			sum.Cg += yCoCg.Cg
			sumSq.Y += yCoCg.Y * yCoCg.Y
			sumSq.Co += yCoCg.Co * yCoCg.Co
			sumSq.Cg += yCoCg.Cg * yCoCg.Cg
			count++
		}
	}

	mean := YCoCg{sum.Y / count, sum.Co / count, sum.Cg / count}
	std := YCoCg{
		Y:  math.Sqrt(math.Max(0, sumSq.Y/count-mean.Y*mean.Y)),
		Co: math.Sqrt(math.Max(0, sumSq.Co/count-mean.Co*mean.Co)),
		Cg: math.Sqrt(math.Max(0, sumSq.Cg/count-mean.Cg*mean.Cg)),
	}
	bboxMin := toYCoCg(colorMin)
	bboxMax := toYCoCg(colorMax)
	lo := YCoCg{
		Y:  math.Max(bboxMin.Y, mean.Y-r.Params.ClampGamma*std.Y),
		Co: math.Max(bboxMin.Co, mean.Co-r.Params.ClampGamma*std.Co),
		Cg: math.Max(bboxMin.Cg, mean.Cg-r.Params.ClampGamma*std.Cg),
	}
	hi := YCoCg{
		Y:  math.Min(bboxMax.Y, mean.Y+r.Params.ClampGamma*std.Y),
		Co: math.Min(bboxMax.Co, mean.Co+r.Params.ClampGamma*std.Co),
		Cg: math.Min(bboxMax.Cg, mean.Cg+r.Params.ClampGamma*std.Cg),
	}
	self := toYCoCg(current.Color[y*r.Width+x])
	lo = YCoCg{
		Y:  math.Min(lo.Y, self.Y),
		Co: math.Min(lo.Co, self.Co),
		Cg: math.Min(lo.Cg, self.Cg),
	}
	hi = YCoCg{
		Y:  math.Max(hi.Y, self.Y),
		Co: math.Max(hi.Co, self.Co),
		Cg: math.Max(hi.Cg, self.Cg),
	}
	clamped := toYCoCg(history).clamp(lo, hi).Vec3()
	return mathutil.V3(
		math.Max(0, clamped.X),
		math.Max(0, clamped.Y),
		math.Max(0, clamped.Z),
	)
}
