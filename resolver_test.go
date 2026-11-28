package scene

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveOrderOverrideManifestThenSearch(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "scene.json")
	writeTestFile(t, filepath.Join(root, "materials", "blue.json"), "manifest")
	writeTestFile(t, filepath.Join(root, "search-a", "materials", "blue.json"), "search-a")
	writeTestFile(t, filepath.Join(root, "search-b", "materials", "blue.json"), "search-b")
	writeTestFile(t, filepath.Join(root, "override.json"), "override")

	overridden, err := NewResolver(manifest, []string{"search-a", "search-b"}, map[string]string{
		"materials/blue.json": "override.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	resolution, err := overridden.Resolve("material", "materials/blue.json")
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Origin != "override" || resolution.Path != filepath.Join(root, "override.json") {
		t.Fatalf("override should win, got %#v", resolution)
	}

	relative, err := NewResolver(manifest, []string{"search-a", "search-b"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolution, err = relative.Resolve("material", "materials/blue.json")
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Origin != "relative" {
		t.Fatalf("manifest-relative path should beat search dirs, got %#v", resolution)
	}

	if err := os.Remove(filepath.Join(root, "materials", "blue.json")); err != nil {
		t.Fatal(err)
	}
	resolution, err = relative.Resolve("material", "materials/blue.json")
	if err != nil {
		t.Fatal(err)
	}
	if resolution.Origin != "search" || resolution.Path != filepath.Join(root, "search-a", "materials", "blue.json") {
		t.Fatalf("first declared search dir should win, got %#v", resolution)
	}
}

func TestBrokenOverrideIsTerminal(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "scene.json")
	writeTestFile(t, filepath.Join(root, "materials", "glass.json"), "valid fallback candidate")

	resolver, err := NewResolver(manifest, nil, map[string]string{
		"materials/glass.json": "missing/override.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	resolution, err := resolver.Resolve("material", "materials/glass.json")
	if err == nil {
		t.Fatal("expected broken explicit override to fail")
	}
	if resolution.Path != "" || resolution.Origin != "override-missing" {
		t.Fatalf("override failure must not fall through, got %#v", resolution)
	}
	if len(resolution.Attempts) != 1 || !strings.Contains(resolution.Attempts[0], "missing/override.json") {
		t.Fatalf("only the override should be attempted, got %#v", resolution.Attempts)
	}
}

func TestSearchKeepsDirectoryComponent(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "scene.json")
	writeTestFile(t, filepath.Join(root, "decoys", "robot.json"), "same basename, different path")

	resolver, err := NewResolver(manifest, []string{"decoys"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolution, err := resolver.Resolve("model", "models/robot.json")
	if err == nil {
		t.Fatal("a same-named file must not satisfy models/robot.json")
	}
	for _, attempt := range resolution.Attempts {
		if filepath.Base(attempt) == "robot.json" && filepath.Base(filepath.Dir(attempt)) == "decoys" {
			t.Fatalf("resolver dropped the models/ directory: %q", attempt)
		}
	}
}

func TestNonRegularExactCandidateDoesNotFallThrough(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "scene.json")
	if err := os.MkdirAll(filepath.Join(root, "materials", "glass.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "search", "materials", "glass.json"), "valid but unreachable")

	resolver, err := NewResolver(manifest, []string{"search"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolution, err := resolver.Resolve("material", "materials/glass.json")
	if err == nil {
		t.Fatal("a directory at the exact reference must not fall through")
	}
	if resolution.Path != "" || resolution.Origin != "invalid" {
		t.Fatalf("unexpected fallback resolution: %#v", resolution)
	}
}

func TestScopedOverrideOnlyAppliesToKind(t *testing.T) {
	root := t.TempDir()
	manifest := filepath.Join(root, "scene.json")
	writeTestFile(t, filepath.Join(root, "shared.json"), "shared")
	writeTestFile(t, filepath.Join(root, "model.json"), "model")

	resolver, err := NewResolver(manifest, nil, map[string]string{
		"model:shared.json": "model.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	model, err := resolver.Resolve("model", "shared.json")
	if err != nil {
		t.Fatal(err)
	}
	if model.Origin != "override" {
		t.Fatalf("scoped model override should apply: %#v", model)
	}
	material, err := resolver.Resolve("material", "shared.json")
	if err != nil {
		t.Fatal(err)
	}
	if material.Origin != "relative" || material.Overridden {
		t.Fatalf("scoped override leaked to another kind: %#v", material)
	}
}

func writeTestFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
