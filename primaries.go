package shotpack

import (
	"fmt"
	"math"
	"strings"
)

type chromaticity struct {
	x float64
	y float64
}

type mat3 [3][3]float64

func rgbTransform(source, destination ColorSpace) (mat3, error) {
	sourceToXYZ, err := colorSpaceToXYZ(source)
	if err != nil {
		return mat3{}, err
	}
	destinationToXYZ, err := colorSpaceToXYZ(destination)
	if err != nil {
		return mat3{}, err
	}
	xyzToDestination, err := invertMat3(destinationToXYZ)
	if err != nil {
		return mat3{}, err
	}
	return multiplyMat3(xyzToDestination, sourceToXYZ), nil
}

func colorSpaceToXYZ(cs ColorSpace) (mat3, error) {
	var red, green, blue chromaticity
	switch normalizeColorName(cs.Primaries) {
	case "bt709", "srgb":
		red = chromaticity{0.640, 0.330}
		green = chromaticity{0.300, 0.600}
		blue = chromaticity{0.150, 0.060}
	case "displayp3", "p3", "p3d65":
		red = chromaticity{0.680, 0.320}
		green = chromaticity{0.265, 0.690}
		blue = chromaticity{0.150, 0.060}
	default:
		return mat3{}, fmt.Errorf("unsupported primaries %q", cs.Primaries)
	}

	var white chromaticity
	switch normalizeColorName(cs.WhitePoint) {
	case "d65":
		white = chromaticity{0.3127, 0.3290}
	default:
		return mat3{}, fmt.Errorf("unsupported white point %q (only D65 is supported)", cs.WhitePoint)
	}

	redXYZ := chromaticityToXYZ(red)
	greenXYZ := chromaticityToXYZ(green)
	blueXYZ := chromaticityToXYZ(blue)
	whiteXYZ := chromaticityToXYZ(white)

	primaries := mat3{
		{redXYZ[0], greenXYZ[0], blueXYZ[0]},
		{redXYZ[1], greenXYZ[1], blueXYZ[1]},
		{redXYZ[2], greenXYZ[2], blueXYZ[2]},
	}
	inverse, err := invertMat3(primaries)
	if err != nil {
		return mat3{}, fmt.Errorf("invalid primaries: %w", err)
	}
	scale := multiplyVec3(inverse, whiteXYZ)
	for row := 0; row < 3; row++ {
		primaries[row][0] *= scale[0]
		primaries[row][1] *= scale[1]
		primaries[row][2] *= scale[2]
	}
	return primaries, nil
}

func chromaticityToXYZ(c chromaticity) [3]float64 {
	return [3]float64{c.x / c.y, 1, (1 - c.x - c.y) / c.y}
}

func multiplyVec3(m mat3, v [3]float64) [3]float64 {
	return [3]float64{
		m[0][0]*v[0] + m[0][1]*v[1] + m[0][2]*v[2],
		m[1][0]*v[0] + m[1][1]*v[1] + m[1][2]*v[2],
		m[2][0]*v[0] + m[2][1]*v[1] + m[2][2]*v[2],
	}
}

func multiplyMat3(a, b mat3) mat3 {
	var out mat3
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			out[row][col] = a[row][0]*b[0][col] + a[row][1]*b[1][col] + a[row][2]*b[2][col]
		}
	}
	return out
}

func invertMat3(m mat3) (mat3, error) {
	det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	if math.Abs(det) < 1e-12 {
		return mat3{}, fmt.Errorf("matrix is singular")
	}
	invDet := 1 / det
	return mat3{
		{
			(m[1][1]*m[2][2] - m[1][2]*m[2][1]) * invDet,
			(m[0][2]*m[2][1] - m[0][1]*m[2][2]) * invDet,
			(m[0][1]*m[1][2] - m[0][2]*m[1][1]) * invDet,
		},
		{
			(m[1][2]*m[2][0] - m[1][0]*m[2][2]) * invDet,
			(m[0][0]*m[2][2] - m[0][2]*m[2][0]) * invDet,
			(m[0][2]*m[1][0] - m[0][0]*m[1][2]) * invDet,
		},
		{
			(m[1][0]*m[2][1] - m[1][1]*m[2][0]) * invDet,
			(m[0][1]*m[2][0] - m[0][0]*m[2][1]) * invDet,
			(m[0][0]*m[1][1] - m[0][1]*m[1][0]) * invDet,
		},
	}, nil
}

func normalizeColorName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.NewReplacer(" ", "", "-", "", "_", "", ".", "").Replace(s)
}
