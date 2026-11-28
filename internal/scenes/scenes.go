package scenes

import (
	"shadowbias/internal/m3"
	"shadowbias/internal/render"
	"shadowbias/internal/scene"
	"shadowbias/internal/shadow"
)

const (
	ContactBall  = 1
	ContactFloor = 2

	SlopeWall  = 1
	SlopeRamp  = 2
	SlopeFloor = 3

	GapSlab  = 1
	GapFloor = 2
)

var (
	matFloor = scene.Material{
		Albedo:        m3.V(.34, .37, .42),
		Checker:       true,
		CheckerScale:  0.32,
		CheckerAlbedo: m3.V(.27, .30, .35),
	}
	matBall = scene.Material{Albedo: m3.V(.88, .37, .18)}
	matWall = scene.Material{Albedo: m3.V(.68, .71, .76)}
	matRamp = scene.Material{
		Albedo:        m3.V(.24, .48, .45),
		Checker:       true,
		CheckerScale:  0.38,
		CheckerAlbedo: m3.V(.20, .41, .39),
	}
	matSlab = scene.Material{Albedo: m3.V(.92, .58, .20)}
)

type Definition struct {
	Mesh   *scene.Mesh
	Light  shadow.Light
	Camera render.Camera
	Target int
	Floor  int
}

func Contact(width, height int) Definition {
	mesh := &scene.Mesh{}
	mesh.AddQuad(
		m3.V(-2.4, 0, -2.4), m3.V(2.4, 0, -2.4),
		m3.V(2.4, 0, 2.4), m3.V(-2.4, 0, 2.4),
		m3.V(0, 1, 0), matFloor, ContactFloor,
	)
	mesh.AddSphere(m3.V(0, .53, 0), .53, 30, 44, matBall, ContactBall)
	return Definition{
		Mesh:  mesh,
		Light: shadow.NewLight(m3.V(-.48, .95, .38)),
		Camera: render.Camera{
			Position: m3.V(1.18, .44, 1.42),
			Target:   m3.V(0, .09, 0),
			Up:       m3.V(0, 1, 0),
			FOVY:     38,
			Width:    width, Height: height,
		},
		Target: ContactBall,
		Floor:  ContactFloor,
	}
}

func WallAndSlope(width, height int) Definition {
	mesh := &scene.Mesh{}
	mesh.AddQuad(
		m3.V(-2.8, 0, -2.6), m3.V(2.8, 0, -2.6),
		m3.V(2.8, 0, 2.6), m3.V(-2.8, 0, 2.6),
		m3.V(0, 1, 0), matFloor, SlopeFloor,
	)
	addRamp(mesh)
	mesh.AddBox(m3.V(.42, .888, -.02), m3.V(.032, .75, 1.10), matWall, SlopeWall)
	return Definition{
		Mesh:  mesh,
		Light: shadow.NewLight(m3.V(-.54, .92, .24)),
		Camera: render.Camera{
			Position: m3.V(3.35, 2.25, 3.45),
			Target:   m3.V(.46, .48, -.02),
			Up:       m3.V(0, 1, 0),
			FOVY:     38,
			Width:    width, Height: height,
		},
		Target: SlopeRamp,
		Floor:  SlopeFloor,
	}
}

func FloatingGap(width, height int) Definition {
	mesh := &scene.Mesh{}
	mesh.AddQuad(
		m3.V(-2.2, 0, -2.2), m3.V(2.2, 0, -2.2),
		m3.V(2.2, 0, 2.2), m3.V(-2.2, 0, 2.2),
		m3.V(0, 1, 0), matFloor, GapFloor,
	)
	mesh.AddBox(m3.V(0, .145, 0), m3.V(1.05, .035, .88), matSlab, GapSlab)
	return Definition{
		Mesh:  mesh,
		Light: shadow.NewLight(m3.V(-.42, .96, .28)),
		Camera: render.Camera{
			Position: m3.V(2.6, .92, 2.8),
			Target:   m3.V(0, .38, 0),
			Up:       m3.V(0, 1, 0),
			FOVY:     32,
			Width:    width, Height: height,
		},
		Target: GapSlab,
		Floor:  GapFloor,
	}
}

func addRamp(mesh *scene.Mesh) {
	const (
		x0 = -0.18
		x1 = 1.82
		y0 = 0.24
		y1 = 1.15
		z0 = -1.02
		z1 = 1.02
		th = 0.14
	)
	yb0, yb1 := y0-th, y1-th
	mesh.AddQuad(
		m3.V(x0, y0, z1), m3.V(x1, y1, z1),
		m3.V(x1, y1, z0), m3.V(x0, y0, z0),
		m3.V(-.45, .89, 0).Normalize(), matRamp, SlopeRamp,
	)
	mesh.AddQuad(
		m3.V(x0, yb0, z1), m3.V(x1, yb1, z1),
		m3.V(x1, y1, z1), m3.V(x0, y0, z1),
		m3.V(0, 0, 1), matRamp, SlopeRamp,
	)
	mesh.AddQuad(
		m3.V(x1, yb1, z0), m3.V(x0, yb0, z0),
		m3.V(x0, y0, z0), m3.V(x1, y1, z0),
		m3.V(0, 0, -1), matRamp, SlopeRamp,
	)
	mesh.AddQuad(
		m3.V(x1, yb1, z1), m3.V(x1, yb1, z0),
		m3.V(x1, y1, z0), m3.V(x1, y1, z1),
		m3.V(1, 0, 0), matRamp, SlopeRamp,
	)
	mesh.AddQuad(
		m3.V(x0, yb0, z0), m3.V(x0, yb0, z1),
		m3.V(x0, y0, z1), m3.V(x0, y0, z0),
		m3.V(-1, 0, 0), matRamp, SlopeRamp,
	)
}

func RampPoint(x, z float64) m3.Vec {
	y := .24 + (x+.18)/2.0*.91
	return m3.V(x, y, z)
}

func RampNormal() m3.Vec {
	return m3.V(-.45, .89, 0).Normalize()
}
