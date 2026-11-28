package viz

import "math"

func pcaNormal(points []point3, neighbors []neighbor) (point3, bool) {
	if len(neighbors) < 3 {
		return point3{}, false
	}
	var center point3
	for _, n := range neighbors {
		for axis := 0; axis < 3; axis++ {
			center[axis] += points[n.pointIndex][axis]
		}
	}
	for axis := 0; axis < 3; axis++ {
		center[axis] /= float64(len(neighbors))
	}

	var covariance [3][3]float64
	for _, n := range neighbors {
		delta := point3{
			points[n.pointIndex][0] - center[0],
			points[n.pointIndex][1] - center[1],
			points[n.pointIndex][2] - center[2],
		}
		for i := 0; i < 3; i++ {
			for j := i; j < 3; j++ {
				covariance[i][j] += delta[i] * delta[j]
			}
		}
	}
	covariance[1][0] = covariance[0][1]
	covariance[2][0] = covariance[0][2]
	covariance[2][1] = covariance[1][2]

	values, vectors := jacobiEigen(covariance)
	trace := values[0] + values[1] + values[2]
	if !isFinite(trace) || trace <= 0 {
		return point3{}, false
	}
	// A line or a single repeated point has no well-defined surface normal.
	if values[1] <= trace*1e-9 {
		return point3{}, false
	}
	normal := vectors[0]
	length := math.Sqrt(normal[0]*normal[0] + normal[1]*normal[1] + normal[2]*normal[2])
	if !isFinite(length) || length < 1e-12 {
		return point3{}, false
	}
	normal[0] /= length
	normal[1] /= length
	normal[2] /= length
	return normal, true
}

// jacobiEigen diagonalizes a real symmetric 3x3 matrix. Eigenvalues and
// eigenvectors are returned in ascending eigenvalue order.
func jacobiEigen(matrix [3][3]float64) ([3]float64, [3]point3) {
	a := matrix
	var v [3][3]float64
	for i := 0; i < 3; i++ {
		v[i][i] = 1
	}

	for iteration := 0; iteration < 32; iteration++ {
		p, q := 0, 1
		largest := math.Abs(a[0][1])
		if value := math.Abs(a[0][2]); value > largest {
			p, q, largest = 0, 2, value
		}
		if value := math.Abs(a[1][2]); value > largest {
			p, q, largest = 1, 2, value
		}
		scale := math.Abs(a[0][0]) + math.Abs(a[1][1]) + math.Abs(a[2][2]) + 1e-300
		if largest <= scale*1e-15 {
			break
		}

		theta := 0.5 * math.Atan2(2*a[p][q], a[q][q]-a[p][p])
		c, s := math.Cos(theta), math.Sin(theta)
		var rotation [3][3]float64
		for i := 0; i < 3; i++ {
			rotation[i][i] = 1
		}
		rotation[p][p] = c
		rotation[p][q] = s
		rotation[q][p] = -s
		rotation[q][q] = c

		a = multiply3(transpose3(rotation), multiply3(a, rotation))
		v = multiply3(v, rotation)
	}

	var values [3]float64
	var vectors [3]point3
	for i := 0; i < 3; i++ {
		values[i] = a[i][i]
		vectors[i] = point3{v[0][i], v[1][i], v[2][i]}
	}
	for i := 0; i < 2; i++ {
		for j := i + 1; j < 3; j++ {
			if values[j] < values[i] {
				values[i], values[j] = values[j], values[i]
				vectors[i], vectors[j] = vectors[j], vectors[i]
			}
		}
	}
	return values, vectors
}

func transpose3(m [3][3]float64) [3][3]float64 {
	return [3][3]float64{
		{m[0][0], m[1][0], m[2][0]},
		{m[0][1], m[1][1], m[2][1]},
		{m[0][2], m[1][2], m[2][2]},
	}
}

func multiply3(a, b [3][3]float64) [3][3]float64 {
	var result [3][3]float64
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			result[i][j] = a[i][0]*b[0][j] + a[i][1]*b[1][j] + a[i][2]*b[2][j]
		}
	}
	return result
}
