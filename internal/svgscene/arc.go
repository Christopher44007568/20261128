package svgscene

import "math"

type cubicCurve struct {
	P1 Point
	P2 Point
	P3 Point
}

// arcToCubics implements SVG's endpoint-to-center elliptical arc conversion.
func arcToCubics(from Point, rx, ry, rotation float64, large, sweep bool, to Point) ([]cubicCurve, error) {
	rx, ry = math.Abs(rx), math.Abs(ry)
	if rx == 0 || ry == 0 || distance(from, to) < 1e-12 {
		return nil, nil
	}
	phi := rotation * math.Pi / 180
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)
	dx, dy := (from.X-to.X)/2, (from.Y-to.Y)/2
	x1 := cosPhi*dx + sinPhi*dy
	y1 := -sinPhi*dx + cosPhi*dy

	lambda := x1*x1/(rx*rx) + y1*y1/(ry*ry)
	if lambda > 1 {
		scale := math.Sqrt(lambda)
		rx *= scale
		ry *= scale
	}
	num := rx*rx*ry*ry - rx*rx*y1*y1 - ry*ry*x1*x1
	den := rx*rx*y1*y1 + ry*ry*x1*x1
	coef := 0.0
	if den > 1e-18 {
		coef = math.Sqrt(math.Max(0, num/den))
	}
	if large == sweep {
		coef = -coef
	}
	cx1 := coef * rx * y1 / ry
	cy1 := -coef * ry * x1 / rx
	cx := cosPhi*cx1 - sinPhi*cy1 + (from.X+to.X)/2
	cy := sinPhi*cx1 + cosPhi*cy1 + (from.Y+to.Y)/2

	ux, uy := (x1-cx1)/rx, (y1-cy1)/ry
	vx, vy := (-x1-cx1)/rx, (-y1-cy1)/ry
	theta1 := math.Atan2(uy, ux)
	delta := math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
	if !sweep && delta > 0 {
		delta -= 2 * math.Pi
	} else if sweep && delta < 0 {
		delta += 2 * math.Pi
	}
	parts := int(math.Ceil(math.Abs(delta) / (math.Pi / 2)))
	if parts < 1 {
		parts = 1
	}
	step := delta / float64(parts)
	var curves []cubicCurve
	for i := 0; i < parts; i++ {
		a1 := theta1 + float64(i)*step
		a2 := a1 + step
		alpha := 4.0 / 3.0 * math.Tan(step/4)

		cos1, sin1 := math.Cos(a1), math.Sin(a1)
		cos2, sin2 := math.Cos(a2), math.Sin(a2)
		p1 := Point{
			X: cx + cosPhi*rx*cos1 - sinPhi*ry*sin1,
			Y: cy + sinPhi*rx*cos1 + cosPhi*ry*sin1,
		}
		p2 := Point{
			X: cx + cosPhi*rx*cos2 - sinPhi*ry*sin2,
			Y: cy + sinPhi*rx*cos2 + cosPhi*ry*sin2,
		}
		c1 := Point{
			X: p1.X - alpha*(cosPhi*rx*sin1+sinPhi*ry*cos1),
			Y: p1.Y - alpha*(sinPhi*rx*sin1-cosPhi*ry*cos1),
		}
		c2 := Point{
			X: p2.X + alpha*(cosPhi*rx*sin2+sinPhi*ry*cos2),
			Y: p2.Y + alpha*(sinPhi*rx*sin2-cosPhi*ry*cos2),
		}
		curves = append(curves, cubicCurve{P1: c1, P2: c2, P3: p2})
	}
	return curves, nil
}
