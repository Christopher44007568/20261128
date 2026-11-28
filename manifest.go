package scene

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadManifest(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read manifest %q: %w", path, err)
	}
	var manifest Manifest
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("decode manifest %q: %w", path, err)
	}
	if err := manifest.validate(); err != nil {
		return nil, fmt.Errorf("manifest %q: %w", path, err)
	}
	return &manifest, nil
}

func (m *Manifest) validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(m.Camera) == "" {
		return errors.New("camera is required")
	}
	if len(m.Objects) == 0 {
		return errors.New("at least one object is required")
	}
	ids := make(map[string]bool, len(m.Objects))
	for i := range m.Objects {
		object := &m.Objects[i]
		if strings.TrimSpace(object.ID) == "" {
			return fmt.Errorf("objects[%d].id is required", i)
		}
		if ids[object.ID] {
			return fmt.Errorf("duplicate object id %q", object.ID)
		}
		ids[object.ID] = true
		if strings.TrimSpace(object.Model) == "" {
			return fmt.Errorf("object %q: model is required", object.ID)
		}
		if strings.TrimSpace(object.Material) == "" {
			return fmt.Errorf("object %q: material is required", object.ID)
		}
		for axis := range object.Scale {
			if object.Scale[axis] == 0 {
				object.Scale[axis] = 1
			}
		}
	}
	if m.Width == 0 {
		m.Width = 960
	}
	if m.Height == 0 {
		m.Height = 540
	}
	if m.Width < 64 || m.Height < 64 || m.Width > 8192 || m.Height > 8192 {
		return fmt.Errorf("unsupported render size %dx%d", m.Width, m.Height)
	}
	return nil
}

func readJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func loadCamera(path string) (Camera, error) {
	var camera Camera
	if err := readJSON(path, &camera); err != nil {
		return Camera{}, err
	}
	if camera.FOV <= 1 || camera.FOV >= 179 {
		return Camera{}, fmt.Errorf("fov must be between 1 and 179, got %g", camera.FOV)
	}
	if camera.Up == ([3]float64{}) {
		camera.Up = [3]float64{0, 1, 0}
	}
	if vec3(camera.Target).Sub(vec3(camera.Position)).Length() < 1e-9 {
		return Camera{}, errors.New("camera position and target must differ")
	}
	forward := vec3(camera.Target).Sub(vec3(camera.Position)).Normalize()
	up := vec3(camera.Up).Normalize()
	if up.Length() < 1e-9 {
		return Camera{}, errors.New("camera up vector must be non-zero")
	}
	if forward.Cross(up).Length() < 1e-9 {
		return Camera{}, errors.New("camera up vector must not be parallel to the view direction")
	}
	return camera, nil
}

func loadMaterial(path string) (Material, error) {
	var material Material
	if err := readJSON(path, &material); err != nil {
		return Material{}, err
	}
	if material.Name == "" {
		material.Name = filepath.Base(path)
	}
	for i := range material.BaseColor {
		if material.BaseColor[i] < 0 || material.BaseColor[i] > 1 {
			return Material{}, fmt.Errorf("baseColor[%d] must be in [0,1]", i)
		}
	}
	if material.Specular < 0 || material.Specular > 1 {
		return Material{}, fmt.Errorf("specular must be in [0,1]")
	}
	return material, nil
}

func loadModel(path string) (Model, error) {
	var model Model
	if err := readJSON(path, &model); err != nil {
		return Model{}, err
	}
	if model.Name == "" {
		model.Name = filepath.Base(path)
	}
	if len(model.Vertices) == 0 || len(model.Triangles) == 0 {
		return Model{}, errors.New("model must contain vertices and triangles")
	}
	for i, triangle := range model.Triangles {
		for _, vertex := range triangle.Vertices {
			if vertex < 0 || vertex >= len(model.Vertices) {
				return Model{}, fmt.Errorf("triangle %d has invalid vertex index %d", i, vertex)
			}
		}
	}
	return model, nil
}
