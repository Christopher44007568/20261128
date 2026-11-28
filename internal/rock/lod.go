package rock

import (
	"fmt"

	"rocklod/internal/geom"
)

type Level struct {
	Index        int
	Name         string
	Subdivisions int
	Mesh         geom.Mesh
}

type Set struct {
	Prototype Prototype
	Levels    []Level
	Sphere    geom.Sphere
}

func BuildSet(proto Prototype) (*Set, error) {
	defs := []struct {
		name string
		sub  int
	}{
		{name: "NEAR / SOURCE", sub: 4},
		{name: "MID / PROXY", sub: 3},
		{name: "FAR / PROXY", sub: 2},
	}
	set := &Set{Prototype: proto}
	spheres := make([]geom.Sphere, 0, len(defs))
	for i, def := range defs {
		directions, indices := icosphere(def.sub)
		mesh := geom.Mesh{
			Name:     fmt.Sprintf("lod-%d", i),
			Vertices: make([]geom.Vec3, len(directions)),
			Indices:  indices,
		}
		for j, dir := range directions {
			mesh.Vertices[j] = proto.Point(dir)
		}
		mesh.Finalize()
		geom.AnchorToGround(&mesh)
		mesh.Finalize()
		if i == 0 {
			mesh.Name = "near-source"
		}
		spheres = append(spheres, mesh.Sphere)
		set.Levels = append(set.Levels, Level{
			Index:        i,
			Name:         def.name,
			Subdivisions: def.sub,
			Mesh:         mesh,
		})
	}
	set.Sphere = geom.MergeSpheres(spheres)
	return set, nil
}

func (s *Set) SharedBounds() geom.Bounds {
	all := make([]geom.Vec3, 0, 4096)
	for i := range s.Levels {
		all = append(all, s.Levels[i].Mesh.Vertices...)
	}
	return geom.BoundsOf(all)
}

func (s *Set) ContactSpread() float64 {
	spread := 0.0
	for i := 1; i < len(s.Levels); i++ {
		d := s.Levels[0].Mesh.Contact.Center.Distance(s.Levels[i].Mesh.Contact.Center)
		if d > spread {
			spread = d
		}
	}
	return spread
}
