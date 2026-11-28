package road

import (
	"math"
	"testing"
)

const eps = 1e-9

func loopPts() []Vec3 {
	return []Vec3{
		V(0, 0, 0), V(45, -10, 3), V(80, 15, 6), V(95, 55, 4),
		V(70, 90, 2), V(30, 95, 5), V(-10, 70, 8), V(-15, 30, 5),
	}
}

func hairpinPts() []Vec3 {
	return []Vec3{
		V(0, 0, 0), V(30, 5, 2), V(55, 25, 6), V(50, 55, 10),
		V(25, 65, 12), V(5, 58, 14), V(0, 35, 17), V(20, 22, 20),
		V(48, 28, 23), V(60, 50, 26), V(52, 78, 29), V(25, 88, 32),
	}
}

func buildFor(t *testing.T, pts []Vec3, closed bool) (*RoadMesh, []Station) {
	t.Helper()
	sp := &Spline{Pts: pts, Closed: closed}
	st := sp.Sample(240, 40)
	frames := BuildFrames(st, closed)
	total := st[len(st)-1].S
	cfg := BankConfig{
		MaxBank: Rad(12), FullCurveK: 1.0 / 18.0,
		NeutralK: 1.0 / 120.0, SlewRate: Rad(12) / 40.0,
	}
	banks := Superelevation(st, frames, total, cfg, closed)
	profile := DefaultProfile(4, 1.5, 0.6)
	return BuildMesh(frames, banks, profile, 0.6, closed), st
}

// Frames must stay orthonormal and right-handed even through the hairpins.
func TestFramesOrthonormalAndRightHanded(t *testing.T) {
	mesh, _ := buildFor(t, hairpinPts(), false)
	for i, f := range mesh.Frames {
		if math.Abs(f.T.Len()-1) > eps || math.Abs(f.R.Len()-1) > eps || math.Abs(f.U.Len()-1) > eps {
			t.Fatalf("station %d frame not unit: %+v", i, f)
		}
		if math.Abs(f.T.Dot(f.R)) > eps || math.Abs(f.T.Dot(f.U)) > eps || math.Abs(f.R.Dot(f.U)) > eps {
			t.Fatalf("station %d frame not orthogonal", i)
		}
		hand := f.T.Cross(f.R).Dot(f.U)
		if math.Abs(hand-1) > eps {
			t.Fatalf("station %d handedness flipped: %v", i, hand)
		}
	}
}

// No top triangle may fold: its normal must keep a positive component along
// the local up axis, which is the direct "no flipped face on sharp bends" rule.
func TestNoFlippedTopFaces(t *testing.T) {
	mesh, _ := buildFor(t, hairpinPts(), false)
	m := len(mesh.Profile)
	// Each station span emits (m-1)*2 top triangles first, then side walls and
	// underside, so only the leading block per span belongs to the top surface.
	topPerSpan := (m - 1) * 2
	spans := len(mesh.Frames) - 1
	for span := 0; span < spans; span++ {
		base := span * meshBlockSize(m)
		for k := 0; k < topPerSpan; k++ {
			tri := mesh.Tris[base+k]
			a, b, c := mesh.Vertices[tri[0]], mesh.Vertices[tri[1]], mesh.Vertices[tri[2]]
			normal := b.Sub(a).Cross(c.Sub(a))
			station := tri[0] / m
			if normal.Dot(mesh.Frames[station].U) <= 0 {
				t.Fatalf("top triangle folded at span %d tri %d station %d", span, k, station)
			}
		}
	}
}

// meshBlockSize is the number of triangles emitted for one station span:
// top quads, two side walls and the underside quads.
func meshBlockSize(m int) int {
	return (m-1)*2 + 4 + (m-1)*2
}

// Closed routes must meet seamlessly: last station coincides with the first,
// and its frame axes match after the twist-correction pass.
func TestClosedSeamless(t *testing.T) {
	mesh, _ := buildFor(t, loopPts(), true)
	n := len(mesh.Frames)
	first, last := mesh.Frames[0], mesh.Frames[n-1]
	if last.Pos.Sub(first.Pos).Len() > 1e-6 {
		t.Fatalf("closed seam position gap %v", last.Pos.Sub(first.Pos).Len())
	}
	for axis, pair := range map[string][2]Vec3{
		"T": {first.T, last.T}, "R": {first.R, last.R}, "U": {first.U, last.U},
	} {
		if pair[0].Sub(pair[1]).Len() > 1e-6 {
			t.Fatalf("closed seam %s axis mismatch", axis)
		}
	}
	if math.Abs(mesh.Bank[0]-mesh.Bank[n-1]) > 1e-9 {
		t.Fatalf("bank not periodic: %v vs %v", mesh.Bank[0], mesh.Bank[n-1])
	}
}

// On a steady left circle the outer (right-hand) edge must rise above the inner
// edge, proving the superelevation sign points into the bend.
func TestBankDirectionOnCircle(t *testing.T) {
	pts := []Vec3{}
	const radius = 20
	for k := 0; k < 12; k++ {
		ang := float64(k) * 2 * math.Pi / 12
		pts = append(pts, V(math.Cos(ang)*radius, math.Sin(ang)*radius, 0))
	}
	mesh, _ := buildFor(t, pts, true)
	// Pick a station well away from any residual transition.
	i := len(mesh.Frames) / 2
	f := mesh.Frames[i]
	if mesh.Bank[i] <= 0 {
		t.Fatalf("expected positive bank on left circle, got %v", mesh.Bank[i])
	}
	m := len(mesh.Profile)
	inner := mesh.Top[i][0]
	outer := mesh.Top[i][m-1]
	if outer.Sub(inner).Dot(f.U) <= 0 {
		t.Fatalf("outer edge not raised above inner edge")
	}
}

// Open routes relax to flat at both ends so a vehicle never starts or finishes
// on a tilted section.
func TestOpenRouteEndsFlat(t *testing.T) {
	mesh, _ := buildFor(t, hairpinPts(), false)
	n := len(mesh.Bank)
	if math.Abs(mesh.Bank[0]) > eps || math.Abs(mesh.Bank[n-1]) > eps {
		t.Fatalf("open ends must be flat, got %v .. %v", mesh.Bank[0], mesh.Bank[n-1])
	}
}

// The sampled centerline must pass exactly through every control point region
// endpoints (interpolation, not approximation).
func TestSplineHitsEndpoints(t *testing.T) {
	pts := hairpinPts()
	sp := &Spline{Pts: pts}
	st := sp.Sample(200, 40)
	if st[0].Pos.Sub(pts[0]).Len() > 1e-6 {
		t.Fatalf("start mismatch %v", st[0].Pos)
	}
	if st[len(st)-1].Pos.Sub(pts[len(pts)-1]).Len() > 1e-6 {
		t.Fatalf("end mismatch %v", st[len(st)-1].Pos)
	}
}

// Every triangle references in-range vertices and the solid is watertight:
// each edge of a closed top surface is shared by exactly two triangles.
func TestMeshIntegrity(t *testing.T) {
	for _, closed := range []bool{true, false} {
		pts := hairpinPts()
		if closed {
			pts = loopPts()
		}
		mesh, _ := buildFor(t, pts, closed)
		for _, tri := range mesh.Tris {
			for _, idx := range tri {
				if idx < 0 || idx >= len(mesh.Vertices) {
					t.Fatalf("triangle index %d out of range", idx)
				}
			}
		}
	}
}

// Watertight solids have every undirected edge shared by exactly two faces.
func TestWatertightEdges(t *testing.T) {
	for _, closed := range []bool{true, false} {
		pts := hairpinPts()
		if closed {
			pts = loopPts()
		}
		mesh, _ := buildFor(t, pts, closed)
		type edge struct{ a, b int }
		counts := map[edge]int{}
		for _, tri := range mesh.Tris {
			for k := 0; k < 3; k++ {
				a, b := tri[k], tri[(k+1)%3]
				if a > b {
					a, b = b, a
				}
				counts[edge{a, b}]++
			}
		}
		boundary := 0
		for e, n := range counts {
			if n != 2 {
				boundary++
				if n > 2 {
					t.Fatalf("non-manifold edge %v shared by %d faces", e, n)
				}
			}
		}
		if boundary != 0 {
			t.Fatalf("closed=%v solid has %d boundary edges (expected watertight)", closed, boundary)
		}
	}
}
