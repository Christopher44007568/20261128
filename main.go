package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"rocklod/internal/geom"
	"rocklod/internal/render"
	"rocklod/internal/report"
	"rocklod/internal/rock"
)

type vectorJSON [3]float64

type metricsFile struct {
	Seed                 uint64            `json:"seed"`
	Prototype            string            `json:"prototype"`
	PrototypeExtent      float64           `json:"prototype_extent"`
	SharedBoundingSphere sphereJSON        `json:"shared_bounding_sphere"`
	Selector             selectorJSON      `json:"selector"`
	Levels               []levelJSON       `json:"levels"`
	Continuity           continuityJSON    `json:"continuity"`
	Artifacts            map[string]string `json:"artifacts"`
}

type sphereJSON struct {
	Center vectorJSON `json:"center"`
	Radius float64    `json:"radius"`
}

type selectorJSON struct {
	NearRatio  float64 `json:"near_ratio"`
	FarRatio   float64 `json:"far_ratio"`
	Hysteresis float64 `json:"hysteresis"`
}

type levelJSON struct {
	Level            int        `json:"level"`
	Name             string     `json:"name"`
	Vertices         int        `json:"vertices"`
	Triangles        int        `json:"triangles"`
	BoundingSphere   sphereJSON `json:"bounding_sphere"`
	CameraRatio      float64    `json:"camera_ratio"`
	SilhouetteError  float64    `json:"silhouette_error"`
	SilhouetteErrorP float64    `json:"silhouette_error_percent"`
	SilhouetteIoU    float64    `json:"silhouette_iou"`
	MismatchPixels   int        `json:"mismatch_pixels"`
	GroundClearance  float64    `json:"ground_clearance"`
	ContactAnchor    vectorJSON `json:"contact_anchor"`
	ContactOffset    float64    `json:"contact_offset"`
}

type continuityJSON struct {
	AllMeshesGrounded  bool    `json:"all_meshes_grounded"`
	MaxContactOffset   float64 `json:"max_contact_offset"`
	SharedPrototype    bool    `json:"shared_shape_prototype"`
	SharedBoundingBall bool    `json:"shared_bounding_sphere_for_switches"`
}

func main() {
	outPath := flag.String("out", "artifacts/rock_lod_report.png", "output report PNG")
	jsonPath := flag.String("json", "artifacts/rock_lod_metrics.json", "output metrics JSON")
	seed := flag.Uint64("seed", 42, "shape prototype seed")
	flag.Parse()

	set, err := rock.BuildSet(rock.DefaultPrototype(*seed))
	if err != nil {
		fatal(err)
	}
	selector := rock.DefaultSelector()
	light := geom.V3(-0.38, 0.82, 0.42)
	ratios := []float64{3.4, 4.9, 7.2}
	canonical := render.SampleCamera(set.Sphere, 3.8, 0.62, 0.28)
	canonical.FOVY = 36

	const maskW, maskH = 306, 158
	refMask := render.RenderSilhouette(&set.Levels[0].Mesh, canonical, maskW, maskH)
	masks := make([]render.Mask, len(set.Levels))
	metrics := make([]report.LODMetric, len(set.Levels))
	jsonLevels := make([]levelJSON, len(set.Levels))
	for i := range set.Levels {
		masks[i] = render.RenderSilhouette(&set.Levels[i].Mesh, canonical, maskW, maskH)
		diff := render.CompareSilhouettes(refMask, masks[i])
		contactOffset := set.Levels[0].Mesh.Contact.Center.Distance(set.Levels[i].Mesh.Contact.Center)
		metrics[i] = report.LODMetric{
			Level:            i,
			Name:             set.Levels[i].Name,
			CameraRatio:      ratios[i],
			Vertices:         set.Levels[i].Mesh.VertexCount(),
			Triangles:        set.Levels[i].Mesh.TriangleCount(),
			SphereRadius:     set.Levels[i].Mesh.Sphere.Radius,
			SphereCenter:     set.Levels[i].Mesh.Sphere.Center,
			GroundClearance:  set.Levels[i].Mesh.Bounds.Min.Y,
			ContactAnchor:    set.Levels[i].Mesh.Contact.Center,
			ContactOffset:    contactOffset,
			Silhouette:       diff,
			SilhouetteWidth:  maskW,
			SilhouetteHeight: maskH,
		}
		jsonLevels[i] = makeLevelJSON(metrics[i])
	}

	canvas := report.Build(report.Data{
		Set:         set,
		Selector:    selector,
		Metrics:     metrics,
		Silhouettes: masks,
		Light:       light,
	})
	if err := writePNG(*outPath, canvas); err != nil {
		fatal(err)
	}

	maxOffset := set.ContactSpread()
	grounded := true
	for i := range set.Levels {
		if math.Abs(set.Levels[i].Mesh.Bounds.Min.Y) > 1e-6 {
			grounded = false
		}
	}
	doc := metricsFile{
		Seed:            *seed,
		Prototype:       set.Prototype.Name,
		PrototypeExtent: set.Prototype.Extent(),
		SharedBoundingSphere: sphereJSON{
			Center: vecJSON(set.Sphere.Center),
			Radius: set.Sphere.Radius,
		},
		Selector: selectorJSON{
			NearRatio:  selector.NearRatio,
			FarRatio:   selector.FarRatio,
			Hysteresis: selector.Hysteresis,
		},
		Levels: jsonLevels,
		Continuity: continuityJSON{
			AllMeshesGrounded:  grounded,
			MaxContactOffset:   maxOffset,
			SharedPrototype:    true,
			SharedBoundingBall: true,
		},
		Artifacts: map[string]string{"report_png": *outPath},
	}
	if err := writeJSON(*jsonPath, doc); err != nil {
		fatal(err)
	}

	fmt.Printf("rock LOD report: %s\n", *outPath)
	fmt.Printf("metrics:         %s\n", *jsonPath)
	for _, m := range metrics {
		fmt.Printf("LOD %d  tris=%-4d  silhouette=%.2f%%  ground_y=%.5f  anchor_delta=%.5f\n",
			m.Level, m.Triangles, m.Silhouette.Error*100, m.GroundClearance, m.ContactOffset)
	}
}

func makeLevelJSON(m report.LODMetric) levelJSON {
	return levelJSON{
		Level:            m.Level,
		Name:             m.Name,
		Vertices:         m.Vertices,
		Triangles:        m.Triangles,
		BoundingSphere:   sphereJSON{Center: vecJSON(m.SphereCenter), Radius: m.SphereRadius},
		CameraRatio:      m.CameraRatio,
		SilhouetteError:  m.Silhouette.Error,
		SilhouetteErrorP: m.Silhouette.Error * 100,
		SilhouetteIoU:    m.Silhouette.IoU,
		MismatchPixels:   m.Silhouette.RefOnly + m.Silhouette.LODOnly,
		GroundClearance:  m.GroundClearance,
		ContactAnchor:    vecJSON(m.ContactAnchor),
		ContactOffset:    m.ContactOffset,
	}
}

func vecJSON(v geom.Vec3) vectorJSON {
	return vectorJSON{v.X, v.Y, v.Z}
}

func writePNG(path string, canvas *render.Canvas) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, canvas.Pix)
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "rocklod:", err)
	os.Exit(1)
}
