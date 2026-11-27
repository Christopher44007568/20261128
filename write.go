package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// FaceGroup is a maximal run of consecutive faces sharing one material.
// With a v/vn/vt/f/usemtl-only subset this is the unit that survives a
// round trip, so groups are derived from material runs.
type FaceGroup struct {
	Name  string
	Mat   int
	Start int // first face index (inclusive)
	End   int // end face index (exclusive)
}

func (m *Model) Groups() []FaceGroup {
	var groups []FaceGroup
	counts := map[int]int{}
	for i, f := range m.Faces {
		if len(groups) > 0 && groups[len(groups)-1].Mat == f.Mat && groups[len(groups)-1].End == i {
			groups[len(groups)-1].End++
			continue
		}
		counts[f.Mat]++
		name := "(none)"
		if f.Mat >= 0 {
			name = m.MatNames[f.Mat]
		}
		groups = append(groups, FaceGroup{
			Name:  fmt.Sprintf("%s#%d", name, counts[f.Mat]),
			Mat:   f.Mat,
			Start: i,
			End:   i + 1,
		})
	}
	return groups
}

func WriteOBJ(path string, m *Model) error {
	var b strings.Builder
	b.WriteString("# objtool round-trip export (subset: v/vt/vn/f/usemtl)\n")
	for _, p := range m.Positions {
		fmt.Fprintf(&b, "v %s %s %s\n", fnum(p.X), fnum(p.Y), fnum(p.Z))
	}
	for _, t := range m.Texcoords {
		fmt.Fprintf(&b, "vt %s %s\n", fnum(t.U), fnum(t.V))
	}
	for _, n := range m.Normals {
		fmt.Fprintf(&b, "vn %s %s %s\n", fnum(n.X), fnum(n.Y), fnum(n.Z))
	}
	cur := -2
	for _, f := range m.Faces {
		if f.Mat != cur {
			cur = f.Mat
			if cur >= 0 {
				fmt.Fprintf(&b, "usemtl %s\n", m.MatNames[cur])
			}
		}
		var sb strings.Builder
		sb.WriteString("f")
		for _, fv := range f.Verts {
			sb.WriteByte(' ')
			sb.WriteString(faceToken(fv))
		}
		sb.WriteByte('\n')
		b.WriteString(sb.String())
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func fnum(x float64) string {
	return strconv.FormatFloat(x, 'g', -1, 64)
}

func faceToken(fv FaceVertex) string {
	v := strconv.Itoa(fv.V + 1)
	switch {
	case fv.VT < 0 && fv.VN < 0:
		return v
	case fv.VN < 0:
		return v + "/" + strconv.Itoa(fv.VT+1)
	case fv.VT < 0:
		return v + "//" + strconv.Itoa(fv.VN+1)
	default:
		return v + "/" + strconv.Itoa(fv.VT+1) + "/" + strconv.Itoa(fv.VN+1)
	}
}
