package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"scenepack"
)

type repeatedFlag []string

func (values *repeatedFlag) String() string {
	return strings.Join(*values, ",")
}

func (values *repeatedFlag) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("value cannot be empty")
	}
	*values = append(*values, value)
	return nil
}

type bundleReport struct {
	Packages []scene.SceneReport `json:"packages"`
}

func main() {
	var (
		manifestPath = flag.String("scene", "", "render one package manifest")
		examplesDir  = flag.String("examples", "", "render every */scene.json package under this directory")
		outPath      = flag.String("out", "", "PNG file for -scene, or output directory for -examples")
		reportPath   = flag.String("report", "", "JSON report path; defaults beside the PNG output")
		width        = flag.Int("width", 0, "override render width")
		height       = flag.Int("height", 0, "override render height")
	)
	var searchDirs, overrides repeatedFlag
	flag.Var(&searchDirs, "search", "additional search directory, repeatable")
	flag.Var(&overrides, "override", "resource override as reference=path, repeatable")
	flag.Parse()

	if (*manifestPath == "") == (*examplesDir == "") {
		flag.Usage()
		fail(errors.New("choose exactly one of -scene or -examples"))
	}
	if *outPath == "" {
		flag.Usage()
		fail(errors.New("-out is required"))
	}
	overrideMap, err := parseOverrides(overrides)
	if err != nil {
		fail(err)
	}
	if *examplesDir != "" {
		err = renderBundle(*examplesDir, *outPath, *reportPath, *width, *height, searchDirs, overrideMap)
	} else {
		err = renderOne(*manifestPath, *outPath, *reportPath, *width, *height, searchDirs, overrideMap)
	}
	if err != nil {
		fail(err)
	}
}

func renderOne(manifestPath, outPath, reportPath string, width, height int, searchDirs []string, overrides map[string]string) error {
	loaded, err := scene.LoadPackage(manifestPath, searchDirs, overrides)
	if err != nil {
		return err
	}
	imageFile, err := renderPackage(loaded, outPath, width, height)
	if err != nil {
		return err
	}
	report := scene.NewSceneReport(loaded, manifestPath)
	report.RenderFile = imageFile
	report.Width, report.Height = renderSize(loaded, width, height)
	if reportPath == "" {
		reportPath = replaceExtension(outPath, ".json")
	}
	if err := writeJSON(reportPath, report); err != nil {
		return err
	}
	printSummary(report)
	return nil
}

func renderBundle(examplesDir, outDir, reportPath string, width, height int, searchDirs []string, overrides map[string]string) error {
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		return fmt.Errorf("read examples directory: %w", err)
	}
	var manifests []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := filepath.Join(examplesDir, entry.Name(), "scene.json")
		if info, statErr := os.Stat(candidate); statErr == nil && info.Mode().IsRegular() {
			manifests = append(manifests, candidate)
		}
	}
	if len(manifests) == 0 {
		return fmt.Errorf("no scene.json packages found under %q", examplesDir)
	}
	sort.Strings(manifests)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	var bundle bundleReport
	for _, manifest := range manifests {
		loaded, loadErr := scene.LoadPackage(manifest, searchDirs, overrides)
		if loadErr != nil {
			return loadErr
		}
		name := safeName(loaded.Manifest.Name)
		imageFile, renderErr := renderPackage(loaded, filepath.Join(outDir, name+".png"), width, height)
		if renderErr != nil {
			return renderErr
		}
		report := scene.NewSceneReport(loaded, manifest)
		report.RenderFile = imageFile
		report.Width, report.Height = renderSize(loaded, width, height)
		bundle.Packages = append(bundle.Packages, report)
		printSummary(report)
	}
	if reportPath == "" {
		reportPath = filepath.Join(outDir, "report.json")
	}
	if err := writeJSON(reportPath, bundle); err != nil {
		return err
	}
	fmt.Printf("report: %s\n", reportPath)
	return nil
}

func renderPackage(loaded *scene.LoadedScene, outPath string, width, height int) (string, error) {
	absolute, err := filepath.Abs(outPath)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		return "", fmt.Errorf("create render directory: %w", err)
	}
	rendered, err := scene.RenderAt(loaded, width, height)
	if err != nil {
		return "", fmt.Errorf("render %q: %w", loaded.Manifest.Name, err)
	}
	file, err := os.Create(absolute)
	if err != nil {
		return "", fmt.Errorf("create PNG: %w", err)
	}
	if err := png.Encode(file, rendered); err != nil {
		file.Close()
		return "", fmt.Errorf("encode PNG: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close PNG: %w", err)
	}
	return absolute, nil
}

func printSummary(report scene.SceneReport) {
	status := "OK"
	if len(report.Failures) > 0 {
		status = fmt.Sprintf("%d placeholder(s)", len(report.Failures))
	}
	fmt.Printf("%-18s %-16s -> %s\n", report.Name, status, report.RenderFile)
	for _, failure := range report.Failures {
		fmt.Printf("  %s %q (source %q)\n", failure.Kind, failure.Reference, failure.SourcePath)
	}
}

func parseOverrides(values []string) (map[string]string, error) {
	result := make(map[string]string, len(values))
	for _, value := range values {
		reference, target, ok := strings.Cut(value, "=")
		if !ok || strings.TrimSpace(reference) == "" || strings.TrimSpace(target) == "" {
			return nil, fmt.Errorf("invalid -override %q, expected reference=path", value)
		}
		result[reference] = target
	}
	return result, nil
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func replaceExtension(path, extension string) string {
	return strings.TrimSuffix(path, filepath.Ext(path)) + extension
}

func renderSize(loaded *scene.LoadedScene, width, height int) (int, int) {
	if width == 0 {
		width = loaded.Manifest.Width
	}
	if height == 0 {
		height = loaded.Manifest.Height
	}
	return width, height
}

func safeName(value string) string {
	value = strings.TrimSpace(value)
	value = strings.NewReplacer("/", "-", "\\", "-", "..", "_").Replace(value)
	if value == "" {
		return "scene"
	}
	return value
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "scenerender:", err)
	os.Exit(1)
}
