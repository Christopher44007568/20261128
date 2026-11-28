package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Camera describes the view. All fields are recorded in the frame record.
type Camera struct {
	Eye    Vec3    `json:"eye"`
	Target Vec3    `json:"target"`
	Up     Vec3    `json:"up"`
	FovY   float64 `json:"fov_y"`
	Near   float64 `json:"near"`
	Far    float64 `json:"far"`
}

// Material is a flat-shaded material with ambient/diffuse terms.
type Material struct {
	Name    string  `json:"name"`
	Color   [3]int  `json:"color"` // RGB 0-255
	Ambient float64 `json:"ambient"`
	Diffuse float64 `json:"diffuse"`
}

// Instance places the unit cube mesh in the world.
type Instance struct {
	ID       string  `json:"id"`
	Material string  `json:"material"`
	Position Vec3    `json:"position"`
	RotY     float64 `json:"rot_y"`
	RotX     float64 `json:"rot_x"`
	Scale    Vec3    `json:"scale"`
}

// Scene is the full deterministic input to the renderer.
type Scene struct {
	Width     int        `json:"width"`
	Height    int        `json:"height"`
	Seed      int64      `json:"seed"`
	Camera    Camera     `json:"camera"`
	LightDir  Vec3       `json:"light_dir"`
	Materials []Material `json:"materials"`
	Instances []Instance `json:"instances"`
}

func LoadScene(path string) (*Scene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Scene
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse scene: %w", err)
	}
	if err := s.validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Scene) validate() error {
	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf("invalid size %dx%d", s.Width, s.Height)
	}
	mats := map[string]bool{}
	for _, m := range s.Materials {
		mats[m.Name] = true
	}
	ids := map[string]bool{}
	for _, inst := range s.Instances {
		if ids[inst.ID] {
			return fmt.Errorf("duplicate instance id %q", inst.ID)
		}
		ids[inst.ID] = true
		if !mats[inst.Material] {
			return fmt.Errorf("instance %q references unknown material %q", inst.ID, inst.Material)
		}
	}
	return nil
}

func (s *Scene) material(name string) Material {
	for _, m := range s.Materials {
		if m.Name == name {
			return m
		}
	}
	return Material{Name: name, Color: [3]int{255, 0, 255}, Ambient: 0.2, Diffuse: 0.8}
}

// DefaultScene returns a deterministic demo scene.
func DefaultScene() *Scene {
	return &Scene{
		Width:  320,
		Height: 240,
		Seed:   1,
		Camera: Camera{
			Eye:    Vec3{4.5, 3.2, 6.0},
			Target: Vec3{0, 0.4, 0},
			Up:     Vec3{0, 1, 0},
			FovY:   45,
			Near:   0.1,
			Far:    100,
		},
		LightDir: Vec3{-0.5, -1, -0.75},
		Materials: []Material{
			{Name: "red", Color: [3]int{214, 64, 56}, Ambient: 0.25, Diffuse: 0.85},
			{Name: "green", Color: [3]int{72, 168, 84}, Ambient: 0.25, Diffuse: 0.85},
			{Name: "blue", Color: [3]int{64, 110, 205}, Ambient: 0.25, Diffuse: 0.85},
			{Name: "amber", Color: [3]int{224, 168, 48}, Ambient: 0.25, Diffuse: 0.85},
		},
		Instances: []Instance{
			{ID: "cube-a", Material: "red", Position: Vec3{-1.4, 0.6, 0}, RotY: 25, Scale: Vec3{1, 1.2, 1}},
			{ID: "cube-b", Material: "green", Position: Vec3{0.2, 0.4, -1.2}, RotY: -15, RotX: 10, Scale: Vec3{0.9, 0.8, 0.9}},
			{ID: "cube-c", Material: "blue", Position: Vec3{1.5, 0.9, 0.4}, RotY: 40, Scale: Vec3{0.8, 1.6, 0.8}},
			{ID: "cube-d", Material: "amber", Position: Vec3{-0.2, 0.25, 1.3}, RotY: 70, Scale: Vec3{0.6, 0.5, 0.6}},
		},
	}
}
