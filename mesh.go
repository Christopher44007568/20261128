package main

type Vertex struct {
	Pos    Vec3
	Normal Vec3
	Color  Vec3
}

type Triangle [3]Vertex

// quad emits two triangles (a,b,c) and (a,c,d); no back-face culling is
// used anywhere, so winding does not matter.
func quad(a, b, c, d Vec3, n Vec3, col Vec3) []Triangle {
	return []Triangle{
		{{Pos: a, Normal: n, Color: col}, {Pos: b, Normal: n, Color: col}, {Pos: c, Normal: n, Color: col}},
		{{Pos: a, Normal: n, Color: col}, {Pos: c, Normal: n, Color: col}, {Pos: d, Normal: n, Color: col}},
	}
}

func MakeBox(center, size Vec3, col Vec3) []Triangle {
	h := size.Scale(0.5)
	mn := center.Sub(h)
	mx := center.Add(h)
	p := [8]Vec3{
		{mn.X, mn.Y, mn.Z}, {mx.X, mn.Y, mn.Z}, {mx.X, mx.Y, mn.Z}, {mn.X, mx.Y, mn.Z},
		{mn.X, mn.Y, mx.Z}, {mx.X, mn.Y, mx.Z}, {mx.X, mx.Y, mx.Z}, {mn.X, mx.Y, mx.Z},
	}
	var tris []Triangle
	tris = append(tris, quad(p[1], p[0], p[3], p[2], Vec3{0, 0, -1}, col)...) // -Z
	tris = append(tris, quad(p[4], p[5], p[6], p[7], Vec3{0, 0, 1}, col)...)  // +Z
	tris = append(tris, quad(p[0], p[4], p[7], p[3], Vec3{-1, 0, 0}, col)...) // -X
	tris = append(tris, quad(p[5], p[1], p[2], p[6], Vec3{1, 0, 0}, col)...)  // +X
	tris = append(tris, quad(p[3], p[7], p[6], p[2], Vec3{0, 1, 0}, col)...)  // +Y
	tris = append(tris, quad(p[4], p[0], p[1], p[5], Vec3{0, -1, 0}, col)...) // -Y
	return tris
}

func MakePlane(y, half float32, col Vec3) []Triangle {
	a := Vec3{-half, y, -half}
	b := Vec3{half, y, -half}
	c := Vec3{half, y, half}
	d := Vec3{-half, y, half}
	return quad(a, d, c, b, Vec3{0, 1, 0}, col)
}

// BuildScene returns the demo scene: a ground plane plus several boxes.
func BuildScene() []Triangle {
	var tris []Triangle
	tris = append(tris, MakePlane(0, 20, Vec3{0.75, 0.75, 0.78})...)
	tris = append(tris, MakeBox(Vec3{-6, 1.5, -2}, Vec3{3, 3, 3}, Vec3{0.85, 0.3, 0.25})...)
	tris = append(tris, MakeBox(Vec3{3, 1, 4}, Vec3{2, 2, 2}, Vec3{0.3, 0.75, 0.35})...)
	tris = append(tris, MakeBox(Vec3{6, 2.5, -5}, Vec3{2.5, 5, 2.5}, Vec3{0.3, 0.45, 0.85})...)
	tris = append(tris, MakeBox(Vec3{-2, 0.75, 6}, Vec3{4, 1.5, 2}, Vec3{0.9, 0.8, 0.3})...)
	tris = append(tris, MakeBox(Vec3{0, 4, -9}, Vec3{2, 8, 2}, Vec3{0.9, 0.9, 0.9})...)
	return tris
}
