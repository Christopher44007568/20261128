package main

import (
	"os"

	"roadgen/internal/road"
)

func writeOBJ(path string, mesh *road.RoadMesh) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return road.WriteOBJ(f, mesh)
}

func writeRaster(outDir string, rt route, mesh *road.RoadMesh, pixel float64) error {
	df := road.BuildDistanceField(mesh, pixel, 12)

	pngPath := outDirPath(outDir, rt.name+"_distance.png")
	pf, err := os.Create(pngPath)
	if err != nil {
		return err
	}
	err = road.WriteDistancePNG(pf, df, road.RenderOptions{
		ContourMeters: 1.0,
		EdgeWidth:     2,
		CenterLine:    true,
	})
	if closeErr := pf.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}

	uvPath := outDirPath(outDir, rt.name+"_uv_distance.png")
	uf, err := os.Create(uvPath)
	if err != nil {
		return err
	}
	if err := road.WriteUVDistancePNG(uf, mesh, 256, 1024); err != nil {
		uf.Close()
		return err
	}
	if err := uf.Close(); err != nil {
		return err
	}

	planPath := outDirPath(outDir, rt.name+"_plan.svg")
	sf, err := os.Create(planPath)
	if err != nil {
		return err
	}
	if err := road.WritePlanSVG(sf, mesh); err != nil {
		sf.Close()
		return err
	}
	sf.Close()

	sectionStation := len(mesh.Frames) / 3
	csPath := outDirPath(outDir, rt.name+"_section.svg")
	cf, err := os.Create(csPath)
	if err != nil {
		return err
	}
	defer cf.Close()
	return road.WriteCrossSectionSVG(cf, mesh, sectionStation)
}

func outDirPath(dir, name string) string {
	return dir + string(os.PathSeparator) + name
}
