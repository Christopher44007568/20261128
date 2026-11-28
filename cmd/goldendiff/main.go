// Command goldendiff manages multi-resolution golden images and compares
// render-path screenshots with per-source error classification.
package main

import (
	"flag"
	"fmt"
	"os"

	"goldendiff/internal/imagediff"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "golden":
		err = cmdGolden(os.Args[2:])
	case "compare":
		err = cmdCompare(os.Args[2:])
	case "demo":
		err = cmdDemo(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `goldendiff - multi-resolution golden image comparison

usage:
  goldendiff golden  -ref ref.png -out golden-dir [-name scene]
  goldendiff compare -golden golden-dir -cur cur.png -out report-dir
  goldendiff demo    -out demo-dir

compare flags also accept threshold overrides; run
'goldendiff compare -h' for the full list.
`)
}

func cmdGolden(args []string) error {
	fs := flag.NewFlagSet("golden", flag.ContinueOnError)
	ref := fs.String("ref", "", "reference screenshot PNG")
	out := fs.String("out", "", "output golden directory")
	name := fs.String("name", "scene", "golden scene name")
	levels := fs.Int("levels", 0, "max pyramid levels (0 = auto)")
	minDim := fs.Int("min-dim", 16, "smallest pyramid edge in pixels")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *ref == "" || *out == "" {
		return fmt.Errorf("golden requires -ref and -out")
	}
	img, err := imagediff.LoadPNG(*ref)
	if err != nil {
		return err
	}
	g := imagediff.NewGolden(*name, img, *levels, *minDim)
	if err := g.Store(*out); err != nil {
		return err
	}
	fmt.Printf("golden %q: %d levels stored in %s\n", *name, len(g.Levels), *out)
	return nil
}

func cmdDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	out := fs.String("out", "demo-out", "output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	scene := imagediff.DefaultDemoScene()
	ref := scene.ReferencePath()
	cur := scene.CurrentPath()
	refPath := *out + "/ref.png"
	curPath := *out + "/cur.png"
	if err := imagediff.SavePNG(refPath, ref); err != nil {
		return err
	}
	if err := imagediff.SavePNG(curPath, cur); err != nil {
		return err
	}
	goldenDir := *out + "/golden"
	g := imagediff.NewGolden("demo-scene", ref, 0, 16)
	if err := g.Store(goldenDir); err != nil {
		return err
	}
	cfg := imagediff.DefaultConfig()
	rep, err := imagediff.Compare(g, cur, cfg, *out+"/report", goldenDir, curPath)
	if err != nil {
		return err
	}
	return writeReport(rep, *out+"/report/report.json")
}
