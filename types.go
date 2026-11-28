package scene

import "fmt"

// Manifest is the package entry point. Every asset reference is resolved
// through the package resolver; paths are never guessed from a file name.
type Manifest struct {
	Name       string            `json:"name"`
	Camera     string            `json:"camera"`
	SearchDirs []string          `json:"searchDirs,omitempty"`
	Overrides  map[string]string `json:"overrides,omitempty"`
	Width      int               `json:"width,omitempty"`
	Height     int               `json:"height,omitempty"`
	Objects    []Object          `json:"objects"`
}

type Object struct {
	ID       string     `json:"id"`
	Model    string     `json:"model"`
	Material string     `json:"material"`
	Position [3]float64 `json:"position,omitempty"`
	Rotation [3]float64 `json:"rotation,omitempty"`
	Scale    [3]float64 `json:"scale,omitempty"`
}

type Camera struct {
	Position [3]float64 `json:"position"`
	Target   [3]float64 `json:"target"`
	Up       [3]float64 `json:"up,omitempty"`
	FOV      float64    `json:"fov"`
}

type Material struct {
	Name      string     `json:"name"`
	BaseColor [3]float64 `json:"baseColor"`
	Specular  float64    `json:"specular,omitempty"`
	Checker   bool       `json:"checker,omitempty"`
}

type Triangle struct {
	Vertices [3]int `json:"vertices"`
}

type Model struct {
	Name      string       `json:"name"`
	Vertices  [][3]float64 `json:"vertices"`
	Triangles []Triangle   `json:"triangles"`
}

// ResourceFailure is retained in the render and the JSON report. Attempts
// lists every exact candidate that was tried, in order.
type ResourceFailure struct {
	Kind       string   `json:"kind"`
	Reference  string   `json:"reference"`
	SourcePath string   `json:"sourcePath"`
	Attempts   []string `json:"attempts"`
	Override   string   `json:"override,omitempty"`
	Reason     string   `json:"reason"`
}

func (f ResourceFailure) Error() string {
	if f.Override != "" {
		return fmt.Sprintf("%s %q failed through explicit override %q: %s",
			f.Kind, f.Reference, f.Override, f.Reason)
	}
	return fmt.Sprintf("%s %q failed: %s", f.Kind, f.Reference, f.Reason)
}

type Resolution struct {
	Reference  string   `json:"reference"`
	Path       string   `json:"path,omitempty"`
	SourcePath string   `json:"sourcePath"`
	Origin     string   `json:"origin"`
	Attempts   []string `json:"attempts"`
	Override   string   `json:"override,omitempty"`
	Overridden bool     `json:"overridden,omitempty"`
}
