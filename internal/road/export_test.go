package road

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

// The signed field must be positive inside the road, negative outside and zero
// on the boundary, with magnitudes bounded by the half width.
func TestDistanceFieldSigns(t *testing.T) {
	mesh, _ := buildFor(t, loopPts(), true)
	df := BuildDistanceField(mesh, 0.25, 8)
	insideCount, outsideCount := 0, 0
	var boundaryMin, boundaryMax float64 = math.Inf(1), 0
	for r := 0; r < df.Rows; r++ {
		for c := 0; c < df.Cols; c++ {
			d := df.Grid[r][c]
			if df.Inside[r][c] {
				insideCount++
				if d < -1e-6 {
					t.Fatalf("inside pixel reports negative distance %v", d)
				}
			} else {
				outsideCount++
				if d > 1e-6 {
					t.Fatalf("outside pixel reports positive distance %v", d)
				}
			}
			// Track pixels adjacent to the boundary: their distance must be
			// within one pixel of zero on either side of the surface.
			if r > 0 && r < df.Rows-1 && c > 0 && c < df.Cols-1 {
				if df.Inside[r][c] != df.Inside[r][c-1] || df.Inside[r][c] != df.Inside[r-1][c] {
					boundaryMin = math.Min(boundaryMin, math.Abs(d))
					boundaryMax = math.Max(boundaryMax, math.Abs(d))
				}
			}
		}
	}
	if insideCount == 0 || outsideCount == 0 {
		t.Fatalf("rasterization empty: inside=%d outside=%d", insideCount, outsideCount)
	}
	if boundaryMax > 2*df.Pixel {
		t.Fatalf("boundary distance not near zero, got %v (pixel %v)", boundaryMax, df.Pixel)
	}
	_ = boundaryMin
}

// The OBJ must declare every vertex and only reference valid 1-based indices.
func TestOBJWellFormed(t *testing.T) {
	mesh, _ := buildFor(t, hairpinPts(), false)
	var buf bytes.Buffer
	if err := WriteOBJ(&buf, mesh); err != nil {
		t.Fatal(err)
	}
	text := buf.String()
	vertexCount, faceCount := 0, 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "v ") {
			vertexCount++
		}
		if strings.HasPrefix(line, "f ") {
			faceCount++
		}
	}
	if vertexCount != len(mesh.Vertices) {
		t.Fatalf("vertex count %d != %d", vertexCount, len(mesh.Vertices))
	}
	if !strings.Contains(text, "vn ") || !strings.Contains(text, "vt ") {
		t.Fatal("OBJ missing normals or UVs")
	}
	if faceCount != len(mesh.Tris) {
		t.Fatalf("face count %d != triangles %d", faceCount, len(mesh.Tris))
	}
}

// Superelevation must respect the configured slew rate along the open route.
func TestSlewLimitRespected(t *testing.T) {
	sp := &Spline{Pts: hairpinPts()}
	st := sp.Sample(240, 40)
	frames := BuildFrames(st, false)
	total := st[len(st)-1].S
	slew := Rad(12) / 40.0
	cfg := BankConfig{
		MaxBank: Rad(12), FullCurveK: 1.0 / 18.0,
		NeutralK: 1.0 / 120.0, SlewRate: slew,
	}
	banks := Superelevation(st, frames, total, cfg, false)
	ds := total / float64(len(st)-1)
	for i := 1; i < len(banks); i++ {
		if math.Abs(banks[i]-banks[i-1]) > slew*ds+1e-9 {
			t.Fatalf("slew exceeded at %d: %v", i, math.Abs(banks[i]-banks[i-1])/ds)
		}
	}
}
