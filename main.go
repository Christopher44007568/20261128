package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: objtool <input.obj> [outdir]")
		os.Exit(2)
	}
	input := os.Args[1]
	outdir := "artifacts"
	if len(os.Args) > 2 {
		outdir = os.Args[2]
	}
	if err := run(input, outdir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(input, outdir string) error {
	if err := os.MkdirAll(outdir, 0o755); err != nil {
		return err
	}
	model, diag, err := ParseOBJ(input)
	if err != nil {
		return err
	}
	fmt.Printf("parsed %s: %d v, %d vt, %d vn, %d f, %d materials, %d groups\n",
		input, len(model.Positions), len(model.Texcoords), len(model.Normals),
		len(model.Faces), len(model.MatNames), len(model.Groups()))
	fmt.Print(diag.Report())

	roundPath := filepath.Join(outdir, "roundtrip.obj")
	if err := WriteOBJ(roundPath, model); err != nil {
		return err
	}
	reloaded, _, err := ParseOBJ(roundPath)
	if err != nil {
		return err
	}

	cam := FitCamera(model, 512, 512)
	outputs := []struct {
		name  string
		model *Model
		shade bool
		group bool
	}{
		{"original.png", model, true, false},
		{"reloaded.png", reloaded, true, false},
		{"groups.png", reloaded, false, true},
	}
	for _, o := range outputs {
		img := render(o.model, cam, o.shade, o.group)
		if err := img.save(filepath.Join(outdir, o.name)); err != nil {
			return err
		}
		fmt.Println("wrote", filepath.Join(outdir, o.name))
	}
	fmt.Println("wrote", roundPath)
	fmt.Print(Verify(model, reloaded, cam))
	return nil
}
