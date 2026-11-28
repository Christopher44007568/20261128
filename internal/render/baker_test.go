package render

import (
	"testing"

	"weathering/internal/math32"
	"weathering/internal/mesh"
	"weathering/internal/weathering"
)

func vec(x, y, z float32) math32.Vec3 { return math32.Vec3{X: x, Y: y, Z: z} }

// TestBakeSeamContinuity verifies the world-space guarantee that makes UV
// seams continuous: points on a welded edge return identical masks regardless
// which adjacent face (and therefore which UV island) supplies the normal.
// The baker only interpolates these same world-space values, so equality here
// rules out any UV-driven discontinuity.
func TestBakeSeamContinuity(t *testing.T) {
	m := mesh.NewCabinet(2.0, 3.2, 1.6, 16)
	s := weathering.NewSampler(m, weathering.DefaultConfig())

	frontNormal := vec(0, 0, 1)
	rightNormal := vec(1, 0, 0)
	for k := 1; k < 16; k++ {
		y := 3.2 * float32(k) / 16
		edgePoint := vec(1, y, 0.8) // welded front-right vertical edge
		fromFront := s.Sample(edgePoint, frontNormal, 0)
		fromRight := s.Sample(edgePoint, rightNormal, 0)
		for name, pair := range map[string][2]float32{
			"wear":     {fromFront.Wear, fromRight.Wear},
			"rain":     {fromFront.Rain, fromRight.Rain},
			"chipping": {fromFront.Chipping, fromRight.Chipping},
		} {
			if d := pair[0] - pair[1]; d > 1e-5 || d < -1e-5 {
				t.Errorf("%s seam mismatch at y=%.2f: %.5f vs %.5f",
					name, y, pair[0], pair[1])
			}
		}
	}

	// Sanity: the baker still fills every island (no rasterization holes).
	img := BakeUVMasks(m, s, 128, BakeTotal)
	covered := 0
	for i := range img.Pix {
		if i%4 == 3 && img.Pix[i] != 0 {
			covered++
		}
	}
	if covered < 10000 {
		t.Fatalf("baker coverage too low: %d filled texels", covered)
	}
}

// TestBakeHorizontalIslandsNoRain ensures the baked rain channel leaves the
// top/bottom islands fully black.
func TestBakeHorizontalIslandsNoRain(t *testing.T) {
	m := mesh.NewCabinet(2.0, 3.2, 1.6, 12)
	s := weathering.NewSampler(m, weathering.DefaultConfig())
	size := 256
	img := BakeUVMasks(m, s, size, BakeRain)

	// Bottom atlas row holds bottom/top/back; check the two horizontal islands
	// (col 0 and col 1) over their interior texels.
	for col := 0; col < 2; col++ {
		x0 := col*size/3 + size/12
		x1 := (col+1)*size/3 - size/12
		y0 := size/2 + size/12
		y1 := size - size/12
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if g := img.Pix[(y*size+x)*4]; g != 0 {
					t.Fatalf("horizontal island col %d has rain %d at (%d,%d)", col, g, x, y)
				}
			}
		}
	}
}
