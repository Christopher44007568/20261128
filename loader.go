package scene

type LoadedObject struct {
	ID              string
	Spec            Object
	Model           *Model
	ModelFailure    *ResourceFailure
	Material        *Material
	MaterialFailure *ResourceFailure
}

type ResourceUse struct {
	Kind       string           `json:"kind"`
	Owner      string           `json:"owner,omitempty"`
	Resolution Resolution       `json:"resolution"`
	Failure    *ResourceFailure `json:"failure,omitempty"`
}

type LoadedScene struct {
	Manifest      Manifest
	Resolver      *Resolver
	Camera        Camera
	CameraFailure *ResourceFailure
	Objects       []LoadedObject
	Resources     []ResourceUse
	Failures      []ResourceFailure
}

// LoadPackage never substitutes a same-named file. Missing or malformed
// models and materials are represented by an explicit failure and a visible
// placeholder during rendering.
func LoadPackage(manifestPath string, cliSearchDirs []string, cliOverrides map[string]string) (*LoadedScene, error) {
	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	searchDirs := append([]string(nil), manifest.SearchDirs...)
	searchDirs = append(searchDirs, cliSearchDirs...)
	overrides := make(map[string]string, len(manifest.Overrides)+len(cliOverrides))
	for reference, target := range manifest.Overrides {
		overrides[reference] = target
	}
	for reference, target := range cliOverrides {
		overrides[reference] = target
	}
	resolver, err := NewResolver(manifestPath, searchDirs, overrides)
	if err != nil {
		return nil, err
	}
	loaded := &LoadedScene{
		Manifest: *manifest,
		Resolver: resolver,
		Camera: Camera{
			Position: [3]float64{4, 3, 7},
			Target:   [3]float64{0, 1, 0},
			Up:       [3]float64{0, 1, 0},
			FOV:      45,
		},
	}

	cameraResolution, cameraErr := resolver.Resolve("camera", manifest.Camera)
	if cameraErr == nil {
		var camera Camera
		camera, cameraErr = loadCamera(cameraResolution.Path)
		if cameraErr == nil {
			loaded.Camera = camera
		}
	}
	loaded.Resources = append(loaded.Resources, ResourceUse{
		Kind: "camera", Resolution: cameraResolution,
	})
	if cameraErr != nil {
		failure := failureFromResolution("camera", cameraResolution, cameraErr)
		loaded.CameraFailure = recordFailure(loaded, failure)
		loaded.Resources[len(loaded.Resources)-1].Failure = loaded.CameraFailure
	}

	for _, object := range manifest.Objects {
		item := LoadedObject{ID: object.ID, Spec: object}
		modelResolution, modelErr := resolver.Resolve("model", object.Model)
		if modelErr == nil {
			var model Model
			model, modelErr = loadModel(modelResolution.Path)
			if modelErr == nil {
				item.Model = &model
			}
		}
		use := ResourceUse{Kind: "model", Owner: object.ID, Resolution: modelResolution}
		if modelErr != nil {
			failure := failureFromResolution("model", modelResolution, modelErr)
			item.ModelFailure = recordFailure(loaded, failure)
			use.Failure = item.ModelFailure
		}
		loaded.Resources = append(loaded.Resources, use)

		materialResolution, materialErr := resolver.Resolve("material", object.Material)
		if materialErr == nil {
			var material Material
			material, materialErr = loadMaterial(materialResolution.Path)
			if materialErr == nil {
				item.Material = &material
			}
		}
		use = ResourceUse{Kind: "material", Owner: object.ID, Resolution: materialResolution}
		if materialErr != nil {
			failure := failureFromResolution("material", materialResolution, materialErr)
			item.MaterialFailure = recordFailure(loaded, failure)
			use.Failure = item.MaterialFailure
		}
		loaded.Resources = append(loaded.Resources, use)
		loaded.Objects = append(loaded.Objects, item)
	}
	return loaded, nil
}

func recordFailure(loaded *LoadedScene, failure ResourceFailure) *ResourceFailure {
	loaded.Failures = append(loaded.Failures, failure)
	stable := failure
	return &stable
}
