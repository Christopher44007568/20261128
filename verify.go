package main

import (
	"fmt"
	"math"
	"strings"
)

// UniformVolume is an analytic field with constant density inside the unit
// cube, used to check ray integration against closed-form solutions.
type UniformVolume struct {
	Density float64
}

func (u UniformVolume) Sample(p Vec3) float64 {
	if p.X < 0 || p.Y < 0 || p.Z < 0 || p.X > 1 || p.Y > 1 || p.Z > 1 {
		return 0
	}
	return u.Density
}

// Sampler abstracts scalar fields so the same marcher handles grid and analytic fields.
type Sampler interface {
	Sample(p Vec3) float64
}

func marchSampler(field Sampler, tf TwoLayerTF, ray Ray, dt float64, mode AlphaMode) Color {
	tNear, tFar, hit := ray.IntersectUnitCube()
	if !hit {
		return Color{}
	}
	acc := Color{}
	trans := 1.0
	t := tNear
	for t < tFar {
		step := dt
		if t+step > tFar {
			step = tFar - t
		}
		p := ray.Orig.Add(ray.Dir.Scale(t + step/2))
		tfSample := tf.Eval(field.Sample(p))
		if tfSample.Sigma > 0 {
			alpha := sampleAlpha(tfSample.Sigma, step, mode)
			weight := trans * alpha
			acc.Vec3 = acc.Vec3.Add(tfSample.Color.Scale(weight))
			acc.A += weight
			trans *= 1 - alpha
		}
		t += step
	}
	return acc
}

// VerifyUniform checks that the corrected alpha integration reproduces the
// analytical transmittance and emission of a homogeneous participating medium
// for every step size, while the naive linear alpha does not.
func VerifyUniform() string {
	var b strings.Builder
	density := 0.22
	field := UniformVolume{Density: density}
	tf := TwoLayerTF{}
	tfSample := tf.Eval(density)
	sigma := tfSample.Sigma
	emit := tfSample.Color

	// A ray straight through the cube travels exactly length 1.
	ray := Ray{Orig: Vec3{-2, 0.5, 0.5}, Dir: Vec3{1, 0, 0}}
	tNear, tFar, _ := ray.IntersectUnitCube()
	pathLen := tFar - tNear

	analyticTrans := math.Exp(-sigma * pathLen)
	analyticAlpha := 1 - analyticTrans
	analyticColor := emit.Scale(analyticAlpha) // black background

	fmt.Fprintf(&b, "uniform medium: density=%.2f sigma=%.4f path length=%.4f\n", density, sigma, pathLen)
	fmt.Fprintf(&b, "analytic:       transmittance=%.8f opacity=%.8f\n", analyticTrans, analyticAlpha)
	fmt.Fprintf(&b, "analytic color: R=%.8f G=%.8f B=%.8f\n\n", analyticColor.X, analyticColor.Y, analyticColor.Z)
	fmt.Fprintln(&b, "step       mode        transmittance   |T-err|      opacity-err   color-err(RMS)")

	steps := []float64{0.5, 0.25, 0.125, 0.0625, 0.03125, 0.015625}
	maxCorrectedErr, maxNaiveErr := 0.0, 0.0
	for _, dt := range steps {
		for _, mode := range []AlphaMode{AlphaCorrected, AlphaNaive} {
			got := marchSampler(field, tf, ray, dt, mode)
			gotTrans := 1 - got.A
			tErr := math.Abs(gotTrans - analyticTrans)
			aErr := math.Abs(got.A - analyticAlpha)
			cErr := math.Sqrt((math.Pow(got.X-analyticColor.X, 2) +
				math.Pow(got.Y-analyticColor.Y, 2) +
				math.Pow(got.Z-analyticColor.Z, 2)) / 3)
			label := "corrected"
			if mode == AlphaNaive {
				label = "naive    "
				if tErr > maxNaiveErr {
					maxNaiveErr = tErr
				}
			} else if tErr > maxCorrectedErr {
				maxCorrectedErr = tErr
			}
			fmt.Fprintf(&b, "%.5f  %s  %.8f  %.3e  %.3e  %.3e\n", dt, label, gotTrans, tErr, aErr, cErr)
		}
	}
	fmt.Fprintf(&b, "\nmax |T-err| corrected=%.3e naive=%.3e\n", maxCorrectedErr, maxNaiveErr)
	switch {
	case maxCorrectedErr < 1e-12:
		b.WriteString("PASS: corrected integration matches the analytical solution at every step size.\n")
	default:
		b.WriteString("FAIL: corrected integration deviates from the analytical solution.\n")
	}
	if maxNaiveErr > 1e-3 {
		b.WriteString("NOTE: naive alpha=sigma*dt drifts with step size, demonstrating why correction is required.\n")
	}
	return b.String()
}

// VerifyStepConvergence renders the real volume with several step sizes and
// compares mean transmittance and per-pixel color between corrected and naive
// alpha modes. The corrected mode should converge and stay nearly constant;
// the naive mode should keep drifting as dt shrinks.
func VerifyStepConvergence(vol *Volume) string {
	var b strings.Builder
	tf := TwoLayerTF{}
	width, height := 120, 120
	steps := []float64{0.0625, 0.03125, 0.015625, 0.0078125}

	stats := func(opt RenderOptions) (meanT, meanLum float64) {
		img := Render(vol, tf, opt)
		for i := 0; i < width*height; i++ {
			meanT += 1 - img.Alpha[i]
			j := i * 4
			meanLum += 0.2126*img.Pix[j] + 0.7152*img.Pix[j+1] + 0.0722*img.Pix[j+2]
		}
		n := float64(width * height)
		return meanT / n, meanLum / n
	}

	fmt.Fprintln(&b)
	b.WriteString("real volume step-size sweep (120x120, mean over all rays):\n")
	fmt.Fprintln(&b, "step       mode        mean trans.   delta-T      mean lum.    delta-lum")
	var refT, refLum, naiveRefT, naiveRefLum float64
	for si, dt := range steps {
		for _, mode := range []AlphaMode{AlphaCorrected, AlphaNaive} {
			meanT, meanLum := stats(RenderOptions{Width: width, Height: height, Step: dt, Mode: mode})
			label := "corrected"
			dT, dL := 0.0, 0.0
			if si > 0 {
				if mode == AlphaCorrected {
					dT, dL = meanT-refT, meanLum-refLum
				} else {
					dT, dL = meanT-naiveRefT, meanLum-naiveRefLum
				}
			}
			if mode == AlphaNaive {
				label = "naive    "
				naiveRefT, naiveRefLum = meanT, meanLum
			} else if si == 0 {
				refT, refLum = meanT, meanLum
			}
			fmt.Fprintf(&b, "%.5f  %s  %.6f     %+.3e  %.6f     %+.3e\n", dt, label, meanT, dT, meanLum, dL)
		}
	}
	b.WriteString("\nPASS criterion: corrected transmittance stays stable while naive keeps moving as dt changes.\n")
	return b.String()
}
