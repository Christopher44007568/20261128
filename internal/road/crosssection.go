package road

// ProfilePoint is one point of the road cross-section in local frame space:
// offset is the lateral distance along R (negative = left), rise is the
// vertical offset along U before superelevation is applied.
type ProfilePoint struct {
	Name   string
	Offset float64
	Rise   float64
}

// DefaultProfile builds a two-lane road with a 2% crown and shoulders that fall
// away at 5%. HalfWidth is the paved lane half width, shoulderWidth the
// shoulder width on each side, thickness the downward slab depth.
func DefaultProfile(halfWidth, shoulderWidth, thickness float64) []ProfilePoint {
	crown := halfWidth * 0.02
	shoulderDrop := shoulderWidth * 0.05
	return []ProfilePoint{
		{"left_shoulder_edge", -(halfWidth + shoulderWidth), -crown - shoulderDrop},
		{"left_lane_edge", -halfWidth, -crown},
		{"crown", 0, 0},
		{"right_lane_edge", halfWidth, -crown},
		{"right_shoulder_edge", halfWidth + shoulderWidth, -crown - shoulderDrop},
	}
}

// RoadMesh holds the generated solid: vertices per station ring plus the
// triangulated top, side walls and (for open routes) end caps.
type RoadMesh struct {
	Profile []ProfilePoint
	Frames  []Frame
	Bank    []float64
	// Top[station][profile] is the top-surface vertex at each station.
	Top [][]Vec3
	// Bottom mirrors the top ring, pushed down along U by Thickness.
	Bottom [][]Vec3
	// Triangles index into the flat vertex list built by BuildVertexList.
	Tris      [][3]int
	Vertices  []Vec3
	UVs       [][2]float64
	Normals   []Vec3
	Closed    bool
	Thickness float64
}

// crossSection applies the bank angle to the profile and returns the local
// ring points. Banking rotates around the tangent T, so the whole section
// (lanes and shoulders) tilts as one rigid body: no point can separate or flip.
func crossSection(f Frame, profile []ProfilePoint, bank float64) []Vec3 {
	pts := make([]Vec3, len(profile))
	for i, p := range profile {
		rAxis := f.R.Rotate(f.T, bank)
		uAxis := f.U.Rotate(f.T, bank)
		pts[i] = f.Pos.Add(rAxis.Scale(p.Offset)).Add(uAxis.Scale(p.Rise))
	}
	return pts
}

// BuildMesh sweeps the profile along the frames and triangulates the surface.
// Consecutive stations form quads split into two triangles; closed loops wrap
// the last ring back to the first, open loops get solid end caps.
func BuildMesh(frames []Frame, banks []float64, profile []ProfilePoint, thickness float64, closed bool) *RoadMesh {
	n := len(frames)
	m := len(profile)
	mesh := &RoadMesh{
		Profile:   profile,
		Frames:    frames,
		Bank:      banks,
		Top:       make([][]Vec3, n),
		Bottom:    make([][]Vec3, n),
		Closed:    closed,
		Thickness: thickness,
	}
	for i, f := range frames {
		ring := crossSection(f, profile, banks[i])
		mesh.Top[i] = ring
		base := make([]Vec3, m)
		for j, p := range ring {
			base[j] = p.Sub(f.U.Scale(thickness))
		}
		mesh.Bottom[i] = base
	}

	// Vertex layout: all top rings, then all bottom rings.
	idx := func(top bool, station, j int) int {
		if top {
			return station*m + j
		}
		return n*m + station*m + j
	}

	addTri := func(a, b, c int) { mesh.Tris = append(mesh.Tris, [3]int{a, b, c}) }

	for i := 0; i < n; i++ {
		next := i + 1
		if closed {
			next = (i + 1) % n
		} else if i == n-1 {
			break
		}
		for j := 0; j+1 < m; j++ {
			a := idx(true, i, j)
			b := idx(true, next, j)
			c := idx(true, next, j+1)
			d := idx(true, i, j+1)
			// Winding chosen so the normal points upward along U.
			addTri(a, b, c)
			addTri(a, c, d)
		}
		// Side walls at both outer profile edges, top to bottom.
		for _, edge := range []int{0, m - 1} {
			at := idx(true, i, edge)
			bt := idx(true, next, edge)
			ab := idx(false, next, edge)
			bb := idx(false, i, edge)
			addTri(at, bt, ab)
			addTri(at, ab, bb)
		}
		// Underside, reverse winding so normals face down.
		for j := 0; j+1 < m; j++ {
			a := idx(false, i, j)
			b := idx(false, next, j)
			c := idx(false, next, j+1)
			d := idx(false, i, j+1)
			addTri(a, b, c)
			addTri(a, c, d)
		}
	}

	if !closed {
		mesh.capEnds(idx, addTri)
	}

	mesh.flatten()
	mesh.computeNormals()
	return mesh
}

// capEnds closes the two open ends of the solid using a triangle fan between
// the top and bottom rings.
func (mesh *RoadMesh) capEnds(idx func(bool, int, int) int, addTri func(int, int, int)) {
	n, m := len(mesh.Frames), len(mesh.Profile)
	cap := func(station int, startFan bool) {
		for j := 0; j+1 < m; j++ {
			t0 := idx(true, station, j)
			t1 := idx(true, station, j+1)
			b0 := idx(false, station, j)
			b1 := idx(false, station, j+1)
			if startFan {
				addTri(t0, b0, b1)
				addTri(t0, b1, t1)
			} else {
				addTri(t0, t1, b1)
				addTri(t0, b1, b0)
			}
		}
	}
	cap(0, true)
	cap(n-1, false)
}

// flatten projects the ring storage into the flat arrays used by exporters and
// assigns planar UVs: u across the section, v along arc length.
func (mesh *RoadMesh) flatten() {
	n, m := len(mesh.Frames), len(mesh.Profile)
	mesh.Vertices = make([]Vec3, 0, 2*n*m)
	mesh.UVs = make([][2]float64, 0, 2*n*m)
	half := mesh.Profile[m-1].Offset
	vAt := func(i int) float64 {
		if mesh.Closed {
			return float64(i) / float64(n)
		}
		return float64(i) / float64(max1(n-1))
	}
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			mesh.Vertices = append(mesh.Vertices, mesh.Top[i][j])
			mesh.UVs = append(mesh.UVs, [2]float64{
				(mesh.Profile[j].Offset + half) / (2 * half),
				vAt(i),
			})
		}
	}
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			mesh.Vertices = append(mesh.Vertices, mesh.Bottom[i][j])
			mesh.UVs = append(mesh.UVs, [2]float64{
				(mesh.Profile[j].Offset + half) / (2 * half),
				vAt(i),
			})
		}
	}
}

func max1(v int) int {
	if v < 1 {
		return 1
	}
	return v
}

// computeNormals averages triangle face normals onto each vertex so the OBJ
// renders smoothly while still preserving the hard shoulder break visually
// through the geometry itself.
func (mesh *RoadMesh) computeNormals() {
	acc := make([]Vec3, len(mesh.Vertices))
	for _, t := range mesh.Tris {
		a, b, c := mesh.Vertices[t[0]], mesh.Vertices[t[1]], mesh.Vertices[t[2]]
		face := b.Sub(a).Cross(c.Sub(a))
		acc[t[0]] = acc[t[0]].Add(face)
		acc[t[1]] = acc[t[1]].Add(face)
		acc[t[2]] = acc[t[2]].Add(face)
	}
	mesh.Normals = make([]Vec3, len(acc))
	for i, v := range acc {
		mesh.Normals[i] = v.Norm()
	}
}

// BankDegrees exposes the bank angle in degrees for reports and SVG output.
func (mesh *RoadMesh) BankDegrees(station int) float64 { return deg(mesh.Bank[station]) }

// ProfileWidth returns the total paved width including both shoulders.
func (mesh *RoadMesh) ProfileWidth() float64 {
	m := len(mesh.Profile)
	return mesh.Profile[m-1].Offset - mesh.Profile[0].Offset
}
