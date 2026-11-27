package render

type Ray struct {
	Origin V3
	Dir    V3
}

func (r Ray) At(t float64) V3 { return r.Origin.Add(r.Dir.Mul(t)) }

type Hit struct {
	T      float64
	Point  V3
	Normal V3
	Box    int
	Ground bool
}
