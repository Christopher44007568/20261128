package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func usage() {
	fmt.Fprintf(os.Stderr, `framediff — deterministic frame recorder and differ (Go stdlib only)

Usage:
  framediff demo    -out scene.json                 write the default scene
  framediff render  -scene scene.json -out runA/    render a frame + record
  framediff verify  -scene scene.json -runs 3       check hash determinism
  framediff compare -a runA -b runB -out cmp/       diff two runs
`)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "demo":
		err = cmdDemo(os.Args[2:])
	case "render":
		err = cmdRender(os.Args[2:])
	case "verify":
		err = cmdVerify(os.Args[2:])
	case "compare":
		err = cmdCompare(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	out := fs.String("out", "scene.json", "output scene file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	data, err := json.MarshalIndent(DefaultScene(), "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", *out)
	return nil
}

func cmdRender(args []string) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	scenePath := fs.String("scene", "scene.json", "scene file")
	out := fs.String("out", "run", "output run directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	scene, err := LoadScene(*scenePath)
	if err != nil {
		return err
	}
	rec, err := renderRun(scene, *out)
	if err != nil {
		return err
	}
	fmt.Printf("rendered %s: pixel_hash=%s draw_calls=%d\n",
		*out, rec.PixelHash, len(rec.DrawOrder))
	return nil
}

func renderRun(scene *Scene, dir string) (*FrameRecord, error) {
	frame := Render(scene)
	return SaveRun(dir, scene, frame)
}

func cmdVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	scenePath := fs.String("scene", "scene.json", "scene file")
	runs := fs.Int("runs", 3, "number of repeat renders")
	if err := fs.Parse(args); err != nil {
		return err
	}
	scene, err := LoadScene(*scenePath)
	if err != nil {
		return err
	}
	if *runs < 2 {
		return fmt.Errorf("need at least 2 runs")
	}
	var first string
	for i := 0; i < *runs; i++ {
		frame := Render(scene)
		hash := PixelHash(frame.Img.Pix)
		fmt.Printf("run %d: pixel_hash=%s\n", i+1, hash)
		if i == 0 {
			first = hash
		} else if hash != first {
			return fmt.Errorf("run %d diverged: %s != %s", i+1, hash, first)
		}
	}
	fmt.Println("deterministic: all hashes identical")
	return nil
}

func cmdCompare(args []string) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	dirA := fs.String("a", "runA", "run directory A")
	dirB := fs.String("b", "runB", "run directory B")
	out := fs.String("out", "cmp", "output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := LoadRun(*dirA)
	if err != nil {
		return fmt.Errorf("load A: %w", err)
	}
	b, err := LoadRun(*dirB)
	if err != nil {
		return fmt.Errorf("load B: %w", err)
	}
	diff, err := Compare(a, b)
	if err != nil {
		return err
	}
	imgPath := filepath.Join(*out, "sidebyside.png")
	if err := WriteSideBySide(imgPath, a, b, diff); err != nil {
		return err
	}
	reportPath := filepath.Join(*out, "report.md")
	if err := WriteReport(reportPath, a, b, diff); err != nil {
		return err
	}
	if diff.Identical {
		fmt.Printf("identical: pixel_hash=%s\n", a.Record.PixelHash)
	} else {
		f := diff.First
		fmt.Printf("diverged: %d/%d pixels differ; first at (%d,%d) A=%s B=%s\n",
			diff.DiffPixels, diff.TotalPixels, f.X, f.Y,
			drawCallLabel(a.Record, f.SeqA), drawCallLabel(b.Record, f.SeqB))
	}
	fmt.Println("wrote", imgPath, "and", reportPath)
	return nil
}
