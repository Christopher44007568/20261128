package glass

// Demo bundles the example scene with stable indices and diagnostic points
// used by the rendered report.
type Demo struct {
	Scene         *Scene
	ThinLayer     int
	BlueLayer     int
	GreenLayer    int
	OverlapPoint  Vec2
	FilamentPoint Vec2
}

// NewDemoScene builds a deterministic blue/green glass composition crossed by
// a hairline filament. The overlap point is deliberately away from the
// filament so the Beer-Lambert check covers only the two large panes.
func NewDemoScene() Demo {
	thin := Layer{
		Name: "hairline filament",
		Shape: Capsule{
			A:      Vec2{X: 0.10, Y: 0.22},
			B:      Vec2{X: 0.90, Y: 0.78},
			Radius: 0.0012,
		},
		ZNear:      0.08,
		ZFar:       0.10,
		Absorption: RGB{R: 18.0, G: 18.0, B: 18.0},
		Thin:       true,
	}

	blue := Layer{
		Name: "blue glass",
		Shape: NewRotatedRect(
			Vec2{X: 0.43, Y: 0.55},
			0.25, 0.28, -10,
		),
		ZNear:      0.18,
		ZFar:       0.26,
		Absorption: RGB{R: 8.0, G: 2.2, B: 0.6},
	}

	green := Layer{
		Name: "green glass",
		Shape: NewRotatedRect(
			Vec2{X: 0.57, Y: 0.47},
			0.25, 0.28, 9,
		),
		ZNear:      0.52,
		ZFar:       0.59,
		Absorption: RGB{R: 6.2, G: 0.9, B: 6.5},
	}

	return Demo{
		Scene: &Scene{Layers: []Layer{
			thin,
			blue,
			green,
		}},
		ThinLayer:     0,
		BlueLayer:     1,
		GreenLayer:    2,
		OverlapPoint:  Vec2{X: 0.50, Y: 0.52},
		FilamentPoint: Vec2{X: 0.50, Y: 0.50},
	}
}
