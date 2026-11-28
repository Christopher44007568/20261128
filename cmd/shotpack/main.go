package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"shotpack"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "shotpack:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return errors.New("a command is required")
	}
	switch args[0] {
	case "render":
		return runRender(args[1:])
	case "inspect":
		return runInspect(args[1:])
	case "restore":
		return runRestore(args[1:])
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `Usage:
  shotpack render  [-out DIR] [-width N] [-height N]
  shotpack inspect [-dir DIR] [-json]
  shotpack restore [-dir DIR] [-out DIR] [-ev EV] [-preserve] [-transfer srgb|linear]

"render" captures one scene at low and high exposure. Every PPM has explicit
exposure, camera, transfer-function, primaries, white-point, and quantization
metadata in manifest.json. "restore" decodes those values instead of inferring
them from filenames.`)
}

func runRender(args []string) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	out := fs.String("out", "screenshot-package", "output package directory")
	width := fs.Int("width", 640, "image width in pixels")
	height := fs.Int("height", 360, "image height in pixels")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	pkg, err := shotpack.DemoPackage(*width, *height)
	if err != nil {
		return err
	}
	if err := pkg.Write(*out); err != nil {
		return err
	}
	fmt.Printf("wrote %s (%d frames)\n", filepath.Join(*out, shotpack.ManifestFilename), len(pkg.Frames))
	for _, frame := range pkg.Frames {
		fmt.Printf("  %-14s %-16s relative EV %+.2f  ISO %.0f  f/%.1f  1/%.0fs\n",
			frame.Metadata.ID, frame.Metadata.File, frame.Metadata.Exposure.RelativeEV,
			frame.Metadata.Camera.ISO, frame.Metadata.Camera.ApertureFNumber,
			1/frame.Metadata.Camera.ShutterSeconds)
	}
	return nil
}

func runInspect(args []string) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	dir := fs.String("dir", "screenshot-package", "package directory")
	asJSON := fs.Bool("json", false, "print the manifest JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	pkg, err := shotpack.LoadPackage(*dir)
	if err != nil {
		return err
	}
	if *asJSON {
		data, err := json.MarshalIndent(pkg.Manifest, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("%s v%d: %s (%dx%d)\n", pkg.Manifest.Format, pkg.Manifest.Version,
		pkg.Manifest.Scene.ID, pkg.Manifest.Scene.Width, pkg.Manifest.Scene.Height)
	for _, frame := range pkg.Frames {
		luminance, err := frame.MeanSceneLuminance()
		if err != nil {
			return err
		}
		meta := frame.Metadata
		fmt.Printf("  %-14s EV %.3f / EV100 %.3f (relative %+.3f, gain %.4f)  %s/%s/%s  mean scene Y %.6f\n",
			meta.ID, meta.Exposure.EV, meta.Exposure.EV100, meta.Exposure.RelativeEV, meta.Exposure.LinearScale,
			meta.ColorSpace.Name, meta.ColorSpace.Primaries, meta.ColorSpace.Transfer, luminance)
	}
	return nil
}

type restoreReport struct {
	Format             string               `json:"format"`
	Version            int                  `json:"version"`
	SourceManifest     string               `json:"source_manifest"`
	GeneratedAt        string               `json:"generated_at"`
	ExposureNormalized bool                 `json:"exposure_normalized"`
	ReferenceEV        float64              `json:"reference_ev"`
	OutputColorSpace   shotpack.ColorSpace  `json:"output_color_space"`
	Frames             []restoreFrameReport `json:"frames"`
}

type restoreFrameReport struct {
	File           string                 `json:"file"`
	OutputExposure outputExposure         `json:"output_exposure"`
	SourceFrame    shotpack.FrameMetadata `json:"source_frame"`
}

type outputExposure struct {
	RelativeEV  float64 `json:"relative_ev"`
	LinearScale float64 `json:"linear_scale"`
}

func runRestore(args []string) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	dir := fs.String("dir", "screenshot-package", "package directory")
	out := fs.String("out", "restored", "output directory")
	referenceEV := fs.Float64("ev", 0, "common display exposure in EV")
	preserve := fs.Bool("preserve", false, "keep each frame's capture exposure")
	transfer := fs.String("transfer", "srgb", "output transfer: srgb or linear")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	outputColor := shotpack.SRGBColorSpace()
	outputColor.Transfer = strings.ToLower(*transfer)
	if outputColor.Transfer != "srgb" && outputColor.Transfer != "linear" {
		return fmt.Errorf("-transfer must be srgb or linear")
	}
	outputColor.Name = "restored " + outputColor.Primaries + " " + outputColor.Transfer
	if err := outputColor.Validate(); err != nil {
		return err
	}
	opts := shotpack.DisplayOptions{
		ReferenceEV:             *referenceEV,
		PreserveCaptureExposure: *preserve,
		OutputColorSpace:        outputColor,
	}

	pkg, err := shotpack.LoadPackage(*dir)
	if err != nil {
		return err
	}
	restored, err := pkg.RestoreAll(opts)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}

	report := restoreReport{
		Format:             "shotpack-restore",
		Version:            1,
		SourceManifest:     filepath.Join(*dir, shotpack.ManifestFilename),
		GeneratedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		ExposureNormalized: !*preserve,
		ReferenceEV:        *referenceEV,
		OutputColorSpace:   outputColor,
		Frames:             make([]restoreFrameReport, 0, len(restored)),
	}
	for i, image := range restored {
		sourceName := restored[i].SourceMetadata.File
		stem := strings.TrimSuffix(sourceName, filepath.Ext(sourceName))
		name := "restored-" + stem + ".ppm"
		path := filepath.Join(*out, name)
		if err := writePPM(path, image.PPM); err != nil {
			return err
		}
		outputScale := image.SourceMetadata.Exposure.LinearScale
		if image.ExposureApplied {
			outputScale = math.Pow(2, image.ReferenceEV)
		}
		report.Frames = append(report.Frames, restoreFrameReport{
			File: name,
			OutputExposure: outputExposure{
				RelativeEV:  math.Log2(outputScale),
				LinearScale: outputScale,
			},
			SourceFrame: image.SourceMetadata,
		})
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(*out, "restore.json"), data, 0o644); err != nil {
		return err
	}
	fmt.Printf("restored %d frames to %s using saved metadata (reference EV %+.2f)\n", len(restored), *out, *referenceEV)
	return nil
}

func writePPM(path string, p shotpack.PPM) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := shotpack.WritePPM(file, p); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
