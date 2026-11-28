package rock

type Selector struct {
	NearRatio  float64
	FarRatio   float64
	Hysteresis float64
	Current    int
}

func DefaultSelector() *Selector {
	return &Selector{
		NearRatio:  3.1,
		FarRatio:   6.2,
		Hysteresis: 0.18,
		Current:    0,
	}
}

func (s *Selector) Update(distance, radius float64) int {
	if radius <= 1e-9 {
		return s.Current
	}
	ratio := distance / radius
	switch s.Current {
	case 0:
		if ratio > s.NearRatio+s.Hysteresis {
			s.Current = 1
		}
	case 1:
		if ratio < s.NearRatio-s.Hysteresis {
			s.Current = 0
		} else if ratio > s.FarRatio+s.Hysteresis {
			s.Current = 2
		}
	default:
		if ratio < s.FarRatio-s.Hysteresis {
			s.Current = 1
		}
	}
	return s.Current
}
