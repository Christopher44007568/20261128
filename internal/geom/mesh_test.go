package geom

import (
	"math"
	"testing"
)

func TestBoundingSphereContainsAllPoints(t *testing.T) {
	points := []Vec3{
		V3(-2.3, 0.1, 0.4),
		V3(1.7, 2.2, -0.8),
		V3(0.2, -1.1, 1.9),
		V3(0.9, 0.7, 0.1),
		V3(-0.4, 1.3, -2.0),
	}
	sphere := BoundingSphere(points)
	for _, p := range points {
		if d := p.Distance(sphere.Center); d > sphere.Radius+1e-9 {
			t.Fatalf("point %v outside sphere: distance %.12f radius %.12f", p, d, sphere.Radius)
		}
	}
}

func TestAnchorToGroundLocksContactPoint(t *testing.T) {
	mesh := Mesh{
		Vertices: []Vec3{
			V3(0.2, 2.1, -0.1),
			V3(-1.0, -0.4, 0.8),
			V3(0.9, -0.4, 0.7),
			V3(0.7, -0.4, -0.9),
			V3(-0.8, -0.4, -1.0),
		},
	}
	mesh.Finalize()
	delta := AnchorToGround(&mesh)
	mesh.Finalize()

	if math.Abs(delta.Y) < 1e-9 {
		t.Fatal("expected a vertical anchor correction")
	}
	if math.Abs(mesh.Bounds.Min.Y) > 1e-9 {
		t.Fatalf("mesh floats or sinks: min y %.12f", mesh.Bounds.Min.Y)
	}
	if math.Hypot(mesh.Contact.Center.X, mesh.Contact.Center.Z) > 1e-9 {
		t.Fatalf("contact center not locked at origin: %v", mesh.Contact.Center)
	}
}

func TestGroundContactTracksLowestBand(t *testing.T) {
	points := []Vec3{
		V3(-0.5, 0, 0.2),
		V3(0.5, 0, 0.2),
		V3(0, 0, -0.5),
		V3(0, 1.4, 0),
	}
	contact := GroundContact(points)
	if contact.Count != 3 {
		t.Fatalf("expected 3 contact samples, got %d", contact.Count)
	}
	if math.Abs(contact.Center.Y) > 1e-9 {
		t.Fatalf("contact plane y = %.12f", contact.Center.Y)
	}
}
