package main

import "math"

type Material struct {
	Name     string
	ID       uint8
	Base     Vec3 // linear-ish RGB 0..1
	Specular float64
}

type Triangle struct {
	V0, V1, V2 Vec3 // world space
	N0, N1, N2 Vec3 // per-vertex normals (world)
	Mat        uint8
	Pass       uint8
	Alpha      float64 // 1 = opaque
}

type Object struct {
	Name string
	Tris []Triangle
}

// Pass IDs
const (
	PassSky         = 0
	PassOpaque      = 1
	PassTransparent = 2
)

var materials = []Material{
	{ID: 0, Name: "none", Base: Vec3{0, 0, 0}},
	{ID: 1, Name: "ground", Base: Vec3{0.45, 0.44, 0.40}, Specular: 0.05},
	{ID: 2, Name: "cube-red", Base: Vec3{0.80, 0.22, 0.18}, Specular: 0.35},
	{ID: 3, Name: "sphere-blue", Base: Vec3{0.20, 0.38, 0.85}, Specular: 0.60},
	{ID: 4, Name: "pillar-green", Base: Vec3{0.25, 0.62, 0.30}, Specular: 0.20},
	{ID: 5, Name: "glass-pane", Base: Vec3{0.85, 0.75, 0.30}, Specular: 0.80},
}

func translate(tris []Triangle, off Vec3) []Triangle {
	out := make([]Triangle, len(tris))
	for i, t := range tris {
		t.V0, t.V1, t.V2 = Add(t.V0, off), Add(t.V1, off), Add(t.V2, off)
		out[i] = t
	}
	return out
}

func makePlane(size float64, mat uint8) []Triangle {
	s := size / 2
	c := [4]Vec3{{-s, 0, -s}, {s, 0, -s}, {s, 0, s}, {-s, 0, s}}
	n := Vec3{0, 1, 0}
	mk := func(a, b, cc Vec3) Triangle {
		return Triangle{V0: a, V1: b, V2: cc, N0: n, N1: n, N2: n, Mat: mat, Pass: PassOpaque, Alpha: 1}
	}
	return []Triangle{mk(c[0], c[1], c[2]), mk(c[0], c[2], c[3])}
}

func makeCube(center Vec3, half float64, mat uint8) []Triangle {
	var tris []Triangle
	faces := [6][4]Vec3{
		{{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1}},     // +z
		{{1, -1, -1}, {-1, -1, -1}, {-1, 1, -1}, {1, 1, -1}}, // -z
		{{1, -1, 1}, {1, -1, -1}, {1, 1, -1}, {1, 1, 1}},     // +x
		{{-1, -1, -1}, {-1, -1, 1}, {-1, 1, 1}, {-1, 1, -1}}, // -x
		{{-1, 1, 1}, {1, 1, 1}, {1, 1, -1}, {-1, 1, -1}},     // +y
		{{-1, -1, -1}, {1, -1, -1}, {1, -1, 1}, {-1, -1, 1}}, // -y
	}
	for _, f := range faces {
		n := Norm(Cross(Sub(f[1], f[0]), Sub(f[2], f[0])))
		idx := [2][3]int{{0, 1, 2}, {0, 2, 3}}
		for _, tri := range idx {
			t := Triangle{Mat: mat, Pass: PassOpaque, Alpha: 1}
			vs := [3]Vec3{f[tri[0]], f[tri[1]], f[tri[2]]}
			for i, v := range vs {
				w := Add(center, Scale(v, half))
				switch i {
				case 0:
					t.V0, t.N0 = w, n
				case 1:
					t.V1, t.N1 = w, n
				case 2:
					t.V2, t.N2 = w, n
				}
			}
			tris = append(tris, t)
		}
	}
	return tris
}

func makeSphere(center Vec3, radius float64, stacks, slices int, mat uint8) []Triangle {
	var tris []Triangle
	pt := func(i, j int) Vec3 {
		theta := math.Pi * float64(i) / float64(stacks)
		phi := 2 * math.Pi * float64(j) / float64(slices)
		return Vec3{
			center.X + radius*math.Sin(theta)*math.Cos(phi),
			center.Y + radius*math.Cos(theta),
			center.Z + radius*math.Sin(theta)*math.Sin(phi),
		}
	}
	for i := 0; i < stacks; i++ {
		for j := 0; j < slices; j++ {
			p00, p10 := pt(i, j), pt(i+1, j)
			p01, p11 := pt(i, j+1), pt(i+1, j+1)
			emit := func(a, b, c Vec3) {
				tris = append(tris, Triangle{
					V0: a, V1: b, V2: c,
					N0: Norm(Sub(a, center)), N1: Norm(Sub(b, center)), N2: Norm(Sub(c, center)),
					Mat: mat, Pass: PassOpaque, Alpha: 1,
				})
			}
			if i > 0 {
				emit(p00, p10, p01)
			}
			if i < stacks-1 {
				emit(p10, p11, p01)
			}
		}
	}
	return tris
}

func makePane(center Vec3, w, h float64, mat uint8) []Triangle {
	hw, hh := w/2, h/2
	c := [4]Vec3{
		{center.X - hw, center.Y - hh, center.Z}, {center.X + hw, center.Y - hh, center.Z},
		{center.X + hw, center.Y + hh, center.Z}, {center.X - hw, center.Y + hh, center.Z},
	}
	n := Vec3{0, 0, 1}
	mk := func(a, b, cc Vec3) Triangle {
		return Triangle{V0: a, V1: b, V2: cc, N0: n, N1: n, N2: n, Mat: mat, Pass: PassTransparent, Alpha: 0.45}
	}
	return []Triangle{mk(c[0], c[1], c[2]), mk(c[0], c[2], c[3])}
}

// BuildScene assembles the world. variant=true perturbs one object and one
// material so the dirty-pixel map has something to localize.
func BuildScene(variant bool) []Object {
	cubePos := Vec3{-1.6, 1.0, 0.4}
	if variant {
		cubePos = Vec3{-0.9, 1.0, 0.9}
	}
	objs := []Object{
		{Name: "ground", Tris: makePlane(16, 1)},
		{Name: "cube", Tris: makeCube(cubePos, 1.0, 2)},
		{Name: "sphere", Tris: makeSphere(Vec3{1.5, 1.1, -0.6}, 1.1, 24, 32, 3)},
		{Name: "pillar", Tris: makeCube(Vec3{0.2, 1.9, -2.6}, 0.55, 4)},
		{Name: "pane", Tris: makePane(Vec3{0.0, 1.3, 1.9}, 3.4, 2.2, 5)},
	}
	// Stretch the pillar so it reads as a column.
	for i := range objs[3].Tris {
		for _, v := range []*Vec3{&objs[3].Tris[i].V0, &objs[3].Tris[i].V1, &objs[3].Tris[i].V2} {
			v.Y = (v.Y-1.9)*3.4 + 1.9
		}
	}
	return objs
}
