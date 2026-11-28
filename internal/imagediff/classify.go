package imagediff

import (
	"image"
	"math"
)

// diffBuffer is the per-pixel working set at one pyramid level.
type diffBuffer struct {
	w, h   int
	dist   []float64 // RGB euclidean distance 0..441
	chDiff [3][]float64
	chBias [3][]float64 // signed current-golden per channel
	cat    []Category
	bad    []bool
}

func newDiffBuffer(w, h int) *diffBuffer {
	n := w * h
	d := &diffBuffer{w: w, h: h,
		dist: make([]float64, n), cat: make([]Category, n),
		bad: make([]bool, n)}
	for c := 0; c < 3; c++ {
		d.chDiff[c] = make([]float64, n)
		d.chBias[c] = make([]float64, n)
	}
	return d
}

// classify compares golden and current images at one level. Features are
// computed at this level's resolution so coarse levels emphasize large-scale
// structure and fine levels preserve AA/texture detail.
func classify(golden, current *image.NRGBA, t Thresholds) *diffBuffer {
	gw, gh := golden.Bounds().Dx(), golden.Bounds().Dy()
	cw, chh := current.Bounds().Dx(), current.Bounds().Dy()
	w, h := minInt(gw, cw), minInt(gh, chh)
	gf := computeFeatures(golden, t)
	cf := computeFeatures(current, t)
	d := newDiffBuffer(w, h)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			gr, gg, gb := pixel(golden, x, y)
			cr, cg, cb := pixel(current, x, y)
			dr := float64(cr) - float64(gr)
			dg := float64(cg) - float64(gg)
			db := float64(cb) - float64(gb)
			d.chBias[0][idx], d.chBias[1][idx], d.chBias[2][idx] = dr, dg, db
			d.chDiff[0][idx] = math.Abs(dr)
			d.chDiff[1][idx] = math.Abs(dg)
			d.chDiff[2][idx] = math.Abs(db)
			dist := math.Sqrt(dr*dr + dg*dg + db*db)
			d.dist[idx] = dist
			if dist <= t.PixelThreshold {
				continue
			}
			d.bad[idx] = true
			d.cat[idx] = attribute(x, y, idx, dist, dr, dg, db, gf, cf, t)
		}
	}
	return d
}

// attribute assigns one error source to a differing pixel:
//
//  1. Geometry: pixel sits on an edge that exists in only one image (a
//     displaced silhouette), or a strong edge-zone difference away from
//     textured detail.
//  2. AntiAliasing: mild difference at a structurally matching edge
//     (coverage/filtering change rather than moved geometry).
//  3. Texture: difference where local luminance variance is high in either
//     image (patterns, noise, detail frequency changes); checked before the
//     strong edge fallback so dense pattern edges stay texture-attributed.
//  4. Color: interior, structurally stable difference (tone/balance shift).
func attribute(x, y, idx int, dist float64, dr, dg, db float64,
	gf, cf *features, t Thresholds) Category {

	gEdge, cEdge := gf.edge[idx], cf.edge[idx]
	gNear, cNear := gf.near[idx], cf.near[idx]
	textured := gf.vari[idx] >= t.TextureVar || cf.vari[idx] >= t.TextureVar

	if gNear || cNear {
		// Edge present on only one side -> the silhouette moved.
		if gEdge != cEdge {
			return CatGeometry
		}
		// Matching edges: mild change is coverage/filtering (AA).
		if dist <= t.AAMaxDiff {
			return CatAntiAliasing
		}
		// Strong change at a matching edge of a textured area is pattern
		// detail, not displaced geometry.
		if textured {
			return CatTexture
		}
		return CatGeometry
	}

	if textured {
		return CatTexture
	}
	return CatColor
}
