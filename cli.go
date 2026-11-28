package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"plyviz/artifact"
	"plyviz/ply"
	"plyviz/viz"
)

type cliConfig struct {
	input     string
	outputDir string
	neighbors int
	render    viz.RenderOptions
}

func defaultCLIConfig() cliConfig {
	return cliConfig{
		outputDir: "out",
		neighbors: 16,
		render:    viz.DefaultRenderOptions(),
	}
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, help, err := parseCLI(args)
	if help {
		printUsage(stdout)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: %v\n\n", err)
		printUsage(stderr)
		return 2
	}

	cloud, err := ply.ReadFile(cfg.input)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: %v\n", err)
		return 1
	}

	colorImage, colorStats, err := viz.RenderColorMap(cloud, cfg.render)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: color map: %v\n", err)
		return 1
	}
	errorsDeg, valid, normalStats, err := viz.EstimateNormalErrors(cloud, cfg.neighbors)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: normal errors: %v\n", err)
		return 1
	}
	if normalStats.Estimated == 0 {
		fmt.Fprintf(stderr,
			"plyviz: normal errors: no vertex yielded a valid local surface normal "+
				"(invalid geometry=%d, zero normal=%d, insufficient neighbors=%d, degenerate=%d)\n",
			normalStats.InvalidGeometry, normalStats.ZeroNormal,
			normalStats.InsufficientNeighbors, normalStats.DegenerateNeighborhood)
		return 1
	}
	errorImage, errorRenderStats, err := viz.RenderNormalErrorMap(cloud, errorsDeg, valid, cfg.render)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: normal error map: %v\n", err)
		return 1
	}
	if errorRenderStats.Plotted == 0 {
		fmt.Fprintf(stderr, "plyviz: normal error map contains no valid points\n")
		return 1
	}

	mappingJSON, err := artifact.EncodeMappingJSON(cloud.Mapping)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: %v\n", err)
		return 1
	}
	mappingCSV, err := artifact.EncodeMappingCSV(cloud.Mapping)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: %v\n", err)
		return 1
	}
	colorPNG, err := artifact.EncodePNG(colorImage)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: color map: %v\n", err)
		return 1
	}
	errorPNG, err := artifact.EncodePNG(errorImage)
	if err != nil {
		fmt.Fprintf(stderr, "plyviz: normal error map: %v\n", err)
		return 1
	}

	files := []artifact.File{
		{Name: artifact.MappingJSONName, Data: mappingJSON},
		{Name: artifact.MappingCSVName, Data: mappingCSV},
		{Name: artifact.ColorMapName, Data: colorPNG},
		{Name: artifact.NormalErrorName, Data: errorPNG},
	}
	if err := artifact.WriteAll(cfg.outputDir, files); err != nil {
		fmt.Fprintf(stderr, "plyviz: %v\n", err)
		return 1
	}

	printReport(stdout, cloud, cfg, colorStats, normalStats)
	for _, path := range artifact.JoinOutputs(cfg.outputDir, files) {
		fmt.Fprintf(stdout, "wrote %s\n", path)
	}
	return 0
}

func parseCLI(args []string) (cliConfig, bool, error) {
	cfg := defaultCLIConfig()
	positionals := make([]string, 0, 1)
	help := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if arg == "-h" || arg == "--help" {
			help = true
			continue
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positionals = append(positionals, arg)
			continue
		}
		name, value, hasValue := splitOption(arg)
		nextValue := func() (string, error) {
			if hasValue {
				return value, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("option %s requires a value", name)
			}
			i++
			return args[i], nil
		}
		switch name {
		case "-o", "--out":
			v, err := nextValue()
			if err != nil {
				return cfg, false, err
			}
			cfg.outputDir = v
		case "--width":
			v, err := nextValue()
			if err != nil {
				return cfg, false, err
			}
			cfg.render.Width, err = parsePositiveInt(name, v)
			if err != nil {
				return cfg, false, err
			}
		case "--height":
			v, err := nextValue()
			if err != nil {
				return cfg, false, err
			}
			cfg.render.Height, err = parsePositiveInt(name, v)
			if err != nil {
				return cfg, false, err
			}
		case "--point-radius":
			v, err := nextValue()
			if err != nil {
				return cfg, false, err
			}
			cfg.render.PointRadius, err = strconv.Atoi(v)
			if err != nil || cfg.render.PointRadius < 0 || cfg.render.PointRadius > 32 {
				return cfg, false, fmt.Errorf("--point-radius must be an integer from 0 to 32")
			}
		case "--neighbors":
			v, err := nextValue()
			if err != nil {
				return cfg, false, err
			}
			cfg.neighbors, err = strconv.Atoi(v)
			if err != nil || cfg.neighbors < 3 || cfg.neighbors > 128 {
				return cfg, false, fmt.Errorf("--neighbors must be an integer from 3 to 128")
			}
		case "--projection":
			v, err := nextValue()
			if err != nil {
				return cfg, false, err
			}
			v = strings.ToLower(v)
			if v != "xy" && v != "xz" && v != "yz" && v != "auto" {
				return cfg, false, fmt.Errorf("--projection must be xy, xz, yz, or auto")
			}
			cfg.render.Projection = v
		default:
			return cfg, false, fmt.Errorf("unknown option %s", name)
		}
	}
	if help {
		return cfg, true, nil
	}
	if len(positionals) != 1 {
		if len(positionals) == 0 {
			return cfg, false, errors.New("missing input PLY file")
		}
		return cfg, false, errors.New("expected exactly one input PLY file")
	}
	if strings.TrimSpace(cfg.outputDir) == "" {
		return cfg, false, errors.New("output directory must not be empty")
	}
	cfg.input = positionals[0]
	return cfg, false, nil
}

func splitOption(arg string) (name, value string, hasValue bool) {
	if index := strings.IndexByte(arg, '='); index >= 0 {
		return arg[:index], arg[index+1:], true
	}
	return arg, "", false
}

func parsePositiveInt(option, value string) (int, error) {
	v, err := strconv.Atoi(value)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", option)
	}
	return v, nil
}

func printReport(out io.Writer, cloud *ply.Cloud, cfg cliConfig, colorStats viz.RenderStats, normalStats viz.NormalErrorStats) {
	fmt.Fprintf(out, "source: %s\n", cloud.Mapping.Source)
	fmt.Fprintf(out, "format: %s %s\n", cloud.Mapping.Format, cloud.Mapping.Version)
	fmt.Fprintf(out, "vertices: %d\n", len(cloud.Vertices))
	fmt.Fprintf(out, "projection: %s\n", colorStats.Projection)
	for _, warning := range cloud.Mapping.Warnings {
		fmt.Fprintf(out, "warning: %s\n", warning)
	}

	fmt.Fprintln(out, "\nfield mapping:")
	tw := tabwriter.NewWriter(out, 0, 4, 1, ' ', 0)
	fmt.Fprintln(tw, "ELEMENT\tINDEX\tPROPERTY\tKIND\tTYPE\tROLE\tBINARY OFFSET")
	for _, field := range cloud.Mapping.Fields {
		role := field.Role
		if role == "" {
			role = "-"
		}
		offset := "-"
		if field.BinaryOffset != nil {
			offset = strconv.FormatInt(*field.BinaryOffset, 10)
		}
		kind := field.Kind
		if field.Kind == "list" {
			kind = "list[" + field.CountType + "]"
		}
		fmt.Fprintf(tw, "%s\t%d\t%s\t%s\t%s\t%s\t%s\n",
			field.Element, field.Index, field.Name, kind, field.Type, role, offset)
	}
	_ = tw.Flush()

	fmt.Fprintf(out, "\npoints plotted: %d, skipped: %d\n", colorStats.Plotted, colorStats.Skipped)
	fmt.Fprintf(out,
		"normal error: valid=%d skipped=%d mean=%.3f° p95=%.3f° max=%.3f° weighted-mean=%.3f°\n",
		normalStats.Estimated, normalStats.Skipped,
		normalStats.MeanDegrees, normalStats.P95Degrees,
		normalStats.MaxDegrees, normalStats.WeightedMeanDegrees)
}

func printUsage(out io.Writer) {
	fmt.Fprint(out, `Usage:
  plyviz [options] <cloud.ply>

Options:
  -o, --out DIR       output directory (default "out")
      --width N       image width (default 800)
      --height N      image height (default 800)
      --projection P  xy, xz, yz, or auto (default "xy")
      --point-radius N
                      point radius in pixels, 0..32 (default 1)
      --neighbors N   PCA neighbors for normal error, 3..128 (default 16)
  -h, --help          show this help

Outputs:
  field-mapping.json  complete header layout and semantic role map
  field-mapping.csv   human-readable field mapping table
  point-cloud-color.png
  normal-error.png    local PCA normal vs. supplied normal, 0..90 degrees

The entire PLY, including unknown properties and trailing elements, is
validated before any output is written. A truncated file exits non-zero and
publishes no output file.
`)
}
