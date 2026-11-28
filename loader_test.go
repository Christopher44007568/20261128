package scene

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExamplePackages(t *testing.T) {
	tests := []struct {
		name         string
		failures     int
		failureKind  string
		failureOwner string
		decoyPath    string
	}{
		{name: "normal"},
		{name: "missing-material", failures: 1, failureKind: "material", failureOwner: "beacon", decoyPath: "decoys/glass.json"},
		{name: "missing-model", failures: 1, failureKind: "model", failureOwner: "robot", decoyPath: "decoys/robot.json"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manifest := filepath.Join("examples", test.name, "scene.json")
			loaded, err := LoadPackage(manifest, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(loaded.Failures) != test.failures {
				t.Fatalf("want %d failures, got %#v", test.failures, loaded.Failures)
			}
			if test.failures == 0 {
				return
			}
			failure := loaded.Failures[0]
			if failure.Kind != test.failureKind {
				t.Fatalf("want %s failure, got %#v", test.failureKind, failure)
			}
			if failure.Reference == "" || failure.SourcePath == "" {
				t.Fatalf("failure must retain a readable source reference: %#v", failure)
			}
			decoy := filepath.Join("examples", test.name, filepath.FromSlash(test.decoyPath))
			for _, attempt := range failure.Attempts {
				if strings.HasSuffix(filepath.ToSlash(attempt), "/"+test.decoyPath) {
					t.Fatalf("same-name decoy was attempted: %q", attempt)
				}
			}
			if info, err := os.Stat(decoy); err != nil || !info.Mode().IsRegular() {
				t.Fatalf("same-name decoy fixture is missing: %s", decoy)
			}
			object := findObject(loaded, test.failureOwner)
			if object == nil {
				t.Fatalf("missing owner %q", test.failureOwner)
			}
			if test.failureKind == "model" && (object.Model != nil || object.ModelFailure == nil) {
				t.Fatalf("missing model should be an explicit placeholder: %#v", object)
			}
			if test.failureKind == "material" && (object.Material != nil || object.MaterialFailure == nil) {
				t.Fatalf("missing material should be an explicit placeholder: %#v", object)
			}
		})
	}
}

func TestNormalPackageUsesOverrideAndSearchDirs(t *testing.T) {
	loaded, err := LoadPackage(filepath.Join("examples", "normal", "scene.json"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Failures) != 0 {
		t.Fatalf("normal package should resolve fully: %#v", loaded.Failures)
	}
	var sawOverride, sawSearch, sawRelative bool
	for _, resource := range loaded.Resources {
		switch resource.Resolution.Origin {
		case "override":
			sawOverride = true
		case "search":
			sawSearch = true
		case "relative":
			sawRelative = true
		}
	}
	if !sawOverride || !sawSearch || !sawRelative {
		t.Fatalf("normal package should exercise all resolution modes: override=%v search=%v relative=%v",
			sawOverride, sawSearch, sawRelative)
	}
}

func TestRenderAllExamplePackages(t *testing.T) {
	for _, name := range []string{"normal", "missing-material", "missing-model"} {
		t.Run(name, func(t *testing.T) {
			loaded, err := LoadPackage(filepath.Join("examples", name, "scene.json"), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			rendered, err := RenderAt(loaded, 320, 180)
			if err != nil {
				t.Fatal(err)
			}
			if rendered.Bounds() != image.Rect(0, 0, 320, 180) {
				t.Fatalf("unexpected bounds: %v", rendered.Bounds())
			}
			if !hasVisualVariation(rendered) {
				t.Fatal("render is blank")
			}
		})
	}
}

func TestMalformedResourceDoesNotFallThroughToSearchDir(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "camera.json"),
		`{"position":[3,2,4],"target":[0,0.5,0],"fov":45}`)
	writeTestFile(t, filepath.Join(root, "model.json"),
		`{"vertices":[[0,0,0],[1,0,0],[0,1,0]],"triangles":[{"vertices":[0,1,2]}]}`)
	writeTestFile(t, filepath.Join(root, "materials", "thing.json"), `{not valid json`)
	writeTestFile(t, filepath.Join(root, "search", "materials", "thing.json"),
		`{"baseColor":[0.1,0.2,0.3]}`)
	writeTestFile(t, filepath.Join(root, "scene.json"), `{
		"name":"bad-parse",
		"camera":"camera.json",
		"searchDirs":["search"],
		"objects":[{"id":"thing","model":"model.json","material":"materials/thing.json"}]
	}`)

	loaded, err := LoadPackage(filepath.Join(root, "scene.json"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Failures) != 1 || loaded.Failures[0].Kind != "material" {
		t.Fatalf("malformed manifest-relative material should fail: %#v", loaded.Failures)
	}
	for _, resource := range loaded.Resources {
		if resource.Kind == "material" && resource.Resolution.Origin != "relative" {
			t.Fatalf("must not fall through after a malformed hit: %#v", resource.Resolution)
		}
	}
}

func TestInvalidCameraUsesSafeFallback(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "camera.json"),
		`{"position":[1,1,1],"target":[1,1,1],"fov":45}`)
	writeTestFile(t, filepath.Join(root, "model.json"),
		`{"vertices":[[0,0,0],[1,0,0],[0,1,0]],"triangles":[{"vertices":[0,1,2]}]}`)
	writeTestFile(t, filepath.Join(root, "material.json"), `{"baseColor":[0.2,0.4,0.6]}`)
	writeTestFile(t, filepath.Join(root, "scene.json"), `{
		"name":"bad-camera",
		"camera":"camera.json",
		"objects":[{"id":"thing","model":"model.json","material":"material.json"}]
	}`)

	loaded, err := LoadPackage(filepath.Join(root, "scene.json"), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.CameraFailure == nil {
		t.Fatal("invalid camera should be reported")
	}
	if loaded.Camera.Position == [3]float64{1, 1, 1} {
		t.Fatalf("invalid camera was not replaced: %#v", loaded.Camera)
	}
	if _, err := RenderAt(loaded, 240, 135); err != nil {
		t.Fatalf("safe fallback camera should render: %v", err)
	}
}

func findObject(loaded *LoadedScene, id string) *LoadedObject {
	for i := range loaded.Objects {
		if loaded.Objects[i].ID == id {
			return &loaded.Objects[i]
		}
	}
	return nil
}

func hasVisualVariation(img *image.RGBA) bool {
	first := img.RGBAAt(0, 0)
	for y := 0; y < img.Bounds().Dy(); y += 4 {
		for x := 0; x < img.Bounds().Dx(); x += 4 {
			if img.RGBAAt(x, y) != first {
				return true
			}
		}
	}
	return false
}
