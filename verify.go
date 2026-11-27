package main

import (
	"fmt"
	"math"
	"strings"
)

func (d *Diagnostics) Report() string {
	var b strings.Builder
	fmt.Fprintf(&b, "== Diagnostics ==\n")
	fmt.Fprintf(&b, "negative indices: %d\n", len(d.Negative))
	for _, n := range d.Negative {
		fmt.Fprintf(&b, "  line %d: token %q resolved to index %d\n", n.Line, n.Token, n.Resolved)
	}
	fmt.Fprintf(&b, "duplicate vertices: %d\n", len(d.Dups))
	for _, dv := range d.Dups {
		fmt.Fprintf(&b, "  v #%d duplicates v #%d at (%s, %s, %s)\n",
			dv.Index, dv.First, fnum(dv.Coord.X), fnum(dv.Coord.Y), fnum(dv.Coord.Z))
	}
	fmt.Fprintf(&b, "faces without material: %d\n", len(d.NoMat))
	for _, mm := range d.NoMat {
		fmt.Fprintf(&b, "  face #%d (line %d) has no usemtl in effect\n", mm.Face, mm.Line)
	}
	if len(d.Bad) > 0 {
		fmt.Fprintf(&b, "malformed/invalid statements: %d\n", len(d.Bad))
		for _, e := range d.Bad {
			fmt.Fprintf(&b, "  line %d: %s (%s)\n", e.Line, e.Why, e.Token)
		}
	}
	if d.Ignored > 0 {
		fmt.Fprintf(&b, "unsupported statements ignored: %d\n", d.Ignored)
	}
	return b.String()
}

func Verify(a, b *Model, cam Camera) string {
	var bld strings.Builder
	ok := true
	check := func(name string, cond bool, detail string) {
		status := "OK"
		if !cond {
			status = "FAIL"
			ok = false
		}
		fmt.Fprintf(&bld, "  [%s] %s%s\n", status, name, detail)
	}
	fmt.Fprintf(&bld, "== Round-trip verification ==\n")
	check("vertex count", len(a.Positions) == len(b.Positions),
		fmt.Sprintf(" (%d -> %d)", len(a.Positions), len(b.Positions)))
	check("texcoord count", len(a.Texcoords) == len(b.Texcoords),
		fmt.Sprintf(" (%d -> %d)", len(a.Texcoords), len(b.Texcoords)))
	check("normal count", len(a.Normals) == len(b.Normals),
		fmt.Sprintf(" (%d -> %d)", len(a.Normals), len(b.Normals)))
	check("face count", len(a.Faces) == len(b.Faces),
		fmt.Sprintf(" (%d -> %d)", len(a.Faces), len(b.Faces)))
	maxDelta := 0.0
	n := len(a.Positions)
	if len(b.Positions) < n {
		n = len(b.Positions)
	}
	for i := 0; i < n; i++ {
		d := vsub(a.Positions[i], b.Positions[i])
		maxDelta = math.Max(maxDelta, math.Max(math.Abs(d.X), math.Max(math.Abs(d.Y), math.Abs(d.Z))))
	}
	check("vertex positions identical", maxDelta == 0,
		fmt.Sprintf(" (max delta %g)", maxDelta))
	topo := len(a.Faces) == len(b.Faces)
	mats := topo
	if topo {
		for i := range a.Faces {
			if len(a.Faces[i].Verts) != len(b.Faces[i].Verts) {
				topo = false
			}
			if a.Faces[i].Mat != b.Faces[i].Mat {
				mats = false
			}
		}
	}
	check("face topology (vertex counts)", topo, "")
	check("material assignment per face", mats, "")
	ga, gb := a.Groups(), b.Groups()
	check("face groups preserved", len(ga) == len(gb),
		fmt.Sprintf(" (%d -> %d)", len(ga), len(gb)))
	ma, mb := silhouette(a, cam), silhouette(b, cam)
	diff := 0
	for i := range ma {
		if ma[i] != mb[i] {
			diff++
		}
	}
	check("silhouette unchanged", diff == 0,
		fmt.Sprintf(" (%d differing pixels)", diff))
	if ok {
		fmt.Fprintf(&bld, "RESULT: PASS\n")
	} else {
		fmt.Fprintf(&bld, "RESULT: FAIL\n")
	}
	return bld.String()
}
