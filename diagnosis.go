package main

import "fmt"

// PixelFinding ties one broken pixel back to the responsible state item.
type PixelFinding struct {
	X, Y       int
	Got        RGB
	Want       RGB
	StatePaths []string
	Evidence   string
}

func (p PixelFinding) Location() string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

// Diagnosis is the structured result of the leak audit.
type Diagnosis struct {
	EntryMismatches   []StateMismatch
	FirstBadPixel     PixelFinding
	BlendWitness      *PixelFinding
	Damage            Rect
	OutsideUntouched  bool
	FixedMatches      bool
	LeakMismatchCount int
	RepairTouched     int
	DamageArea        int
	ScissorFixedCount int
	BlendFixedCount   int
}

// Diagnose compares the deterministic frames and attributes each failure
// class to a state snapshot item via single-item counterfactual replays.
func Diagnose(frames *VariantFrames) Diagnosis {
	leakEntry := leakPassEntry()
	mismatches := DiffState(passTwoExpectedEntry(), leakEntry)

	firstX, firstY := firstMismatch(frames.Normal, frames.Leak)
	firstFinding := attributePixel(frames, firstX, firstY, "first-bad-pixel")

	blendWitness := findBlendOnlyWitness(frames)
	_, leakCount := countMismatches(frames.Normal, frames.Leak)
	scissorFixed, blendFixed := countCounterfactualFixes(frames)

	damage := passTwoDamageRect()
	damageArea := (damage.X1 - damage.X0 + 1) * (damage.Y1 - damage.Y0 + 1)
	return Diagnosis{
		EntryMismatches:   mismatches,
		FirstBadPixel:     firstFinding,
		BlendWitness:      blendWitness,
		Damage:            damage,
		OutsideUntouched:  outsideDamageUnchanged(frames.Normal, frames.Leak, damage),
		FixedMatches:      framesIdentical(frames.Normal, frames.Fixed),
		LeakMismatchCount: leakCount,
		RepairTouched:     frames.RepairTouched,
		DamageArea:        damageArea,
		ScissorFixedCount: scissorFixed,
		BlendFixedCount:   blendFixed,
	}
}

// countCounterfactualFixes counts leak-bad pixels that become correct when
// exactly one state item group is restored to the pass-two contract.
func countCounterfactualFixes(frames *VariantFrames) (scissorFixed, blendFixed int) {
	for y := 0; y < frameHeight; y++ {
		for x := 0; x < frameWidth; x++ {
			if pixelEqualAt(frames.Normal, frames.Leak, x, y) {
				continue
			}
			if pixelEqualAt(frames.Normal, frames.ScissorCF, x, y) {
				scissorFixed++
			}
			if pixelEqualAt(frames.Normal, frames.BlendCF, x, y) {
				blendFixed++
			}
		}
	}
	return scissorFixed, blendFixed
}

func attributePixel(frames *VariantFrames, x, y int, evidence string) PixelFinding {
	idx := frames.Normal.index(x, y)
	want := quantize(frames.Normal.Color[idx])
	got := quantize(frames.Leak.Color[idx])

	var paths []string
	if pixelEqualAt(frames.Normal, frames.ScissorCF, x, y) {
		paths = append(paths, "render_state.scissor.enabled")
		paths = append(paths, "render_state.scissor.rect")
	}
	if pixelEqualAt(frames.Normal, frames.BlendCF, x, y) {
		paths = append(paths, "render_state.blend.mode")
	}
	if len(paths) == 0 {
		paths = append(paths, "render_state.unknown")
	}
	return PixelFinding{X: x, Y: y, Got: got, Want: want, StatePaths: paths, Evidence: evidence}
}

func findBlendOnlyWitness(frames *VariantFrames) *PixelFinding {
	for y := 0; y < frameHeight; y++ {
		for x := 0; x < frameWidth; x++ {
			if pixelEqualAt(frames.Normal, frames.Leak, x, y) {
				continue
			}
			scissorStillBroken := !pixelEqualAt(frames.Normal, frames.ScissorCF, x, y)
			blendFixed := pixelEqualAt(frames.Normal, frames.BlendCF, x, y)
			if scissorStillBroken && blendFixed {
				finding := attributePixel(frames, x, y, "blend-only-witness")
				return &finding
			}
		}
	}
	return nil
}

func firstMismatch(want, got *Framebuffer) (x, y int) {
	for y := 0; y < want.Height; y++ {
		for x := 0; x < want.Width; x++ {
			if !pixelEqualAt(want, got, x, y) {
				return x, y
			}
		}
	}
	return -1, -1
}

func countMismatches(want, got *Framebuffer) (int, int) {
	total := 0
	for i := range want.Color {
		if quantize(want.Color[i]) != quantize(got.Color[i]) {
			total++
		}
	}
	return 0, total
}

func outsideDamageUnchanged(normal, leak *Framebuffer, damage Rect) bool {
	for y := 0; y < normal.Height; y++ {
		for x := 0; x < normal.Width; x++ {
			if damage.contains(x, y) {
				continue
			}
			if !pixelEqualAt(normal, leak, x, y) {
				return false
			}
		}
	}
	return true
}

func framesIdentical(a, b *Framebuffer) bool {
	for i := range a.Color {
		if quantize(a.Color[i]) != quantize(b.Color[i]) {
			return false
		}
		if a.Stencil[i] != b.Stencil[i] {
			return false
		}
	}
	return true
}

func pixelEqualAt(a, b *Framebuffer, x, y int) bool {
	idx := a.index(x, y)
	return quantize(a.Color[idx]) == quantize(b.Color[idx])
}
