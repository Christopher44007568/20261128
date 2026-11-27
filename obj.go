package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Vec3 struct{ X, Y, Z float64 }
type Vec2 struct{ U, V float64 }

type FaceVertex struct{ V, VT, VN int } // 0-based, -1 = absent

type Face struct {
	Verts []FaceVertex
	Mat   int // index into Model.MatNames, -1 = no material
	Line  int // 1-based source line
}

type Model struct {
	Positions []Vec3
	Texcoords []Vec2
	Normals   []Vec3
	Faces     []Face
	MatNames  []string
}

type NegIndex struct {
	Line     int
	Token    string
	Resolved int // 1-based resolved index, 0 if unresolvable
}

type DupVertex struct {
	Index int // 1-based index of the duplicate
	First int // 1-based index of first occurrence
	Coord Vec3
}

type MissingMat struct {
	Face int // 1-based face number
	Line int
}

type BadIndex struct {
	Line  int
	Token string
	Why   string
}

type Diagnostics struct {
	Negative []NegIndex
	Dups     []DupVertex
	NoMat    []MissingMat
	Bad      []BadIndex
	Ignored  int // unsupported statements
}

func ParseOBJ(path string) (*Model, *Diagnostics, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	m := &Model{}
	d := &Diagnostics{}
	mat := -1
	matMap := map[string]int{}
	lines := strings.Split(string(data), "\n")
	for i, raw := range lines {
		lineNo := i + 1
		line := raw
		if c := strings.Index(line, "#"); c >= 0 {
			line = line[:c]
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "v":
			p, ok := parseVec3(fields[1:])
			if !ok {
				d.Bad = append(d.Bad, BadIndex{lineNo, line, "malformed v"})
				continue
			}
			m.Positions = append(m.Positions, p)
		case "vt":
			if len(fields) < 3 {
				d.Bad = append(d.Bad, BadIndex{lineNo, line, "malformed vt"})
				continue
			}
			u, e1 := strconv.ParseFloat(fields[1], 64)
			v, e2 := strconv.ParseFloat(fields[2], 64)
			if e1 != nil || e2 != nil {
				d.Bad = append(d.Bad, BadIndex{lineNo, line, "malformed vt"})
				continue
			}
			m.Texcoords = append(m.Texcoords, Vec2{u, v})
		case "vn":
			p, ok := parseVec3(fields[1:])
			if !ok {
				d.Bad = append(d.Bad, BadIndex{lineNo, line, "malformed vn"})
				continue
			}
			m.Normals = append(m.Normals, p)
		case "usemtl":
			name := strings.TrimSpace(strings.TrimPrefix(line, "usemtl"))
			if name == "" {
				d.Bad = append(d.Bad, BadIndex{lineNo, line, "usemtl without name"})
				mat = -1
				continue
			}
			idx, ok := matMap[name]
			if !ok {
				idx = len(m.MatNames)
				matMap[name] = idx
				m.MatNames = append(m.MatNames, name)
			}
			mat = idx
		case "f":
			if len(fields) < 4 {
				d.Bad = append(d.Bad, BadIndex{lineNo, line, "face with < 3 vertices"})
				continue
			}
			f := Face{Mat: mat, Line: lineNo}
			bad := false
			for _, tok := range fields[1:] {
				fv, ok := parseFaceVertex(tok, m, d, lineNo)
				if !ok {
					bad = true
					break
				}
				f.Verts = append(f.Verts, fv)
			}
			if bad {
				continue
			}
			if mat < 0 {
				d.NoMat = append(d.NoMat, MissingMat{Face: len(m.Faces) + 1, Line: lineNo})
			}
			m.Faces = append(m.Faces, f)
		default:
			d.Ignored++
		}
	}
	seen := map[Vec3]int{}
	for i, p := range m.Positions {
		if first, ok := seen[p]; ok {
			d.Dups = append(d.Dups, DupVertex{Index: i + 1, First: first + 1, Coord: p})
		} else {
			seen[p] = i
		}
	}
	return m, d, nil
}

func parseVec3(fields []string) (Vec3, bool) {
	if len(fields) < 3 {
		return Vec3{}, false
	}
	x, e1 := strconv.ParseFloat(fields[0], 64)
	y, e2 := strconv.ParseFloat(fields[1], 64)
	z, e3 := strconv.ParseFloat(fields[2], 64)
	if e1 != nil || e2 != nil || e3 != nil {
		return Vec3{}, false
	}
	return Vec3{x, y, z}, true
}

func parseFaceVertex(tok string, m *Model, d *Diagnostics, line int) (FaceVertex, bool) {
	parts := strings.Split(tok, "/")
	if len(parts) > 3 {
		d.Bad = append(d.Bad, BadIndex{line, tok, "too many slashes"})
		return FaceVertex{}, false
	}
	fv := FaceVertex{V: -1, VT: -1, VN: -1}
	resolve := func(s string, count int) (int, bool) {
		n, err := strconv.Atoi(s)
		if err != nil {
			d.Bad = append(d.Bad, BadIndex{line, tok, "non-integer index"})
			return 0, false
		}
		var r int
		switch {
		case n > 0:
			r = n - 1
		case n < 0:
			r = count + n
			res := 0
			if r >= 0 && r < count {
				res = r + 1
			}
			d.Negative = append(d.Negative, NegIndex{Line: line, Token: tok, Resolved: res})
		default:
			d.Bad = append(d.Bad, BadIndex{line, tok, "index 0 is invalid"})
			return 0, false
		}
		if r < 0 || r >= count {
			d.Bad = append(d.Bad, BadIndex{line, tok, fmt.Sprintf("index %d out of range (have %d)", n, count)})
			return 0, false
		}
		return r, true
	}
	v, ok := resolve(parts[0], len(m.Positions))
	if !ok {
		return fv, false
	}
	fv.V = v
	if len(parts) >= 2 && parts[1] != "" {
		t, ok := resolve(parts[1], len(m.Texcoords))
		if !ok {
			return fv, false
		}
		fv.VT = t
	}
	if len(parts) == 3 && parts[2] != "" {
		n, ok := resolve(parts[2], len(m.Normals))
		if !ok {
			return fv, false
		}
		fv.VN = n
	}
	return fv, true
}
