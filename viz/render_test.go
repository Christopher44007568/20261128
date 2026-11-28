package viz

import (
	"image/color"
	"math"
	"testing"

	"plyviz/ply"
)

func testMapping(roles ...ply.Role) ply.Mapping {
	m := ply.Mapping{Roles: make(map[string]*ply.RoleMapping)}
	for i, role := range roles {
		m.Roles[string(role)] = &ply.RoleMapping{Property: string(role), Index: i, Type: "float32"}
	}
	return m
}

func TestRenderColorMapUsesRGB(t *testing.T) {
	colors := []color.RGBA{
		{R: 255, G: 0, B: 0, A: 255},
		{R: 0, G: 255, B: 0, A: 255},
		{R: 0, G: 0, B: 255, A: 255},
		{R: 255, G: 255, B: 255, A: 255},
	}
	positions := [][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}}
	cloud := &ply.Cloud{Mapping: testMapping(
		ply.RoleX, ply.RoleY, ply.RoleZ,
		ply.RoleRed, ply.RoleGreen, ply.RoleBlue,
	)}
	for i, p := range positions {
		cloud.Vertices = append(cloud.Vertices, ply.Vertex{
			X: p[0], Y: p[1], Z: 0,
			R: colors[i].R, G: colors[i].G, B: colors[i].B,
			HasColor: true,
		})
	}
	opt := DefaultRenderOptions()
	opt.Width, opt.Height = 96, 96
	opt.PointRadius = 0
	img, stats, err := RenderColorMap(cloud, opt)
	if err != nil {
		t.Fatalf("RenderColorMap: %v", err)
	}
	if stats.Plotted != 4 {
		t.Fatalf("plotted = %d, want 4", stats.Plotted)
	}
	for _, want := range colors {
		found := false
		for y := 0; y < img.Bounds().Dy() && !found; y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				got := img.RGBAAt(x, y)
				if got == want {
					found = true
					break
				}
			}
		}
		if !found {
			t.Errorf("rendered image does not contain color %+v", want)
		}
	}
}

func TestPlaneNormalErrors(t *testing.T) {
	cloud := &ply.Cloud{Mapping: testMapping(
		ply.RoleX, ply.RoleY, ply.RoleZ,
		ply.RoleNormalX, ply.RoleNormalY, ply.RoleNormalZ,
		ply.RoleConfidence,
	)}
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			cloud.Vertices = append(cloud.Vertices, ply.Vertex{
				X: float64(x), Y: float64(y), Z: 0,
				NX: 0, NY: 0, NZ: 1,
				Confidence: 0.5, HasNormal: true, HasConfidence: true,
			})
		}
	}
	cloud.Vertices[12].NX = 1
	cloud.Vertices[12].NZ = 0

	errorsDeg, valid, stats, err := EstimateNormalErrors(cloud, 16)
	if err != nil {
		t.Fatalf("EstimateNormalErrors: %v", err)
	}
	if stats.Estimated != 25 {
		t.Fatalf("estimated = %d, want 25 (stats %+v)", stats.Estimated, stats)
	}
	for i := range errorsDeg {
		if !valid[i] {
			t.Fatalf("vertex %d unexpectedly invalid", i)
		}
		if i == 12 {
			if math.Abs(errorsDeg[i]-90) > 1e-5 {
				t.Errorf("twisted normal error = %v, want 90", errorsDeg[i])
			}
		} else if errorsDeg[i] > 1e-5 {
			t.Errorf("flat normal error[%d] = %v, want 0", i, errorsDeg[i])
		}
	}
	if stats.MaxDegrees < 89.9 {
		t.Errorf("max error = %v, want about 90", stats.MaxDegrees)
	}
	opt := DefaultRenderOptions()
	opt.Width, opt.Height = 80, 80
	_, renderStats, err := RenderNormalErrorMap(cloud, errorsDeg, valid, opt)
	if err != nil {
		t.Fatalf("RenderNormalErrorMap: %v", err)
	}
	if renderStats.Plotted != 25 {
		t.Errorf("normal error map plotted = %d, want 25", renderStats.Plotted)
	}
}

func TestLineNeighborhoodRejected(t *testing.T) {
	cloud := &ply.Cloud{Mapping: testMapping(
		ply.RoleX, ply.RoleY, ply.RoleZ,
		ply.RoleNormalX, ply.RoleNormalY, ply.RoleNormalZ,
	)}
	for i := 0; i < 9; i++ {
		cloud.Vertices = append(cloud.Vertices, ply.Vertex{
			X: float64(i), Y: 0, Z: 0,
			NX: 0, NY: 0, NZ: 1, HasNormal: true,
		})
	}
	_, valid, stats, err := EstimateNormalErrors(cloud, 8)
	if err != nil {
		t.Fatalf("EstimateNormalErrors: %v", err)
	}
	if stats.Estimated != 0 || stats.DegenerateNeighborhood != 9 {
		t.Errorf("stats = %+v, want all nine degenerate", stats)
	}
	for i, ok := range valid {
		if ok {
			t.Errorf("line vertex %d marked valid", i)
		}
	}
}

func TestRotatedPlaneNormalErrors(t *testing.T) {
	cloud := &ply.Cloud{Mapping: testMapping(
		ply.RoleX, ply.RoleY, ply.RoleZ,
		ply.RoleNormalX, ply.RoleNormalY, ply.RoleNormalZ,
	)}
	normalLength := math.Sqrt(1.5)
	for v := 0; v < 6; v++ {
		for u := 0; u < 6; u++ {
			x := float64(u)
			y := float64(v)
			z := float64(u+v) * 0.5
			cloud.Vertices = append(cloud.Vertices, ply.Vertex{
				X: x, Y: y, Z: z,
				NX:        -0.5 / normalLength,
				NY:        -0.5 / normalLength,
				NZ:        1 / normalLength,
				HasNormal: true,
			})
		}
	}
	errorsDeg, valid, stats, err := EstimateNormalErrors(cloud, 16)
	if err != nil {
		t.Fatalf("EstimateNormalErrors: %v", err)
	}
	if stats.Estimated != len(cloud.Vertices) {
		t.Fatalf("estimated = %d, want %d", stats.Estimated, len(cloud.Vertices))
	}
	for i := range errorsDeg {
		if !valid[i] || errorsDeg[i] > 1e-4 {
			t.Fatalf("rotated plane vertex %d: valid=%v error=%v", i, valid[i], errorsDeg[i])
		}
	}
}
