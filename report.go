package scene

type SceneReport struct {
	Name       string            `json:"name"`
	Manifest   string            `json:"manifest"`
	Width      int               `json:"width"`
	Height     int               `json:"height"`
	Camera     Camera            `json:"camera"`
	Resources  []ResourceUse     `json:"resources"`
	Failures   []ResourceFailure `json:"failures"`
	RenderFile string            `json:"renderFile,omitempty"`
}

func NewSceneReport(loaded *LoadedScene, manifestPath string) SceneReport {
	return SceneReport{
		Name:      loaded.Manifest.Name,
		Manifest:  manifestPath,
		Width:     loaded.Manifest.Width,
		Height:    loaded.Manifest.Height,
		Camera:    loaded.Camera,
		Resources: append([]ResourceUse{}, loaded.Resources...),
		Failures:  append([]ResourceFailure{}, loaded.Failures...),
	}
}
