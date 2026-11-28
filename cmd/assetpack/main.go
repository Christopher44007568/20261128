package main

import (
	"fmt"
	"os"
	"path/filepath"

	"assetpack/asset"
	"assetpack/fixtures"
	"assetpack/pack"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = cmdBuild(os.Args[2:])
	case "verify":
		err = cmdVerify(os.Args[2:])
	case "verify-all":
		err = cmdVerifyAll(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "assetpack: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  assetpack build --out DIR [complete|missing-texture|cycle|duplicate-id|all]
  assetpack verify PACKAGE_DIR
  assetpack verify-all --out DIR`)
}

type flags struct {
	out  string
	rest []string
}

func parseFlags(args []string) *flags {
	f := &flags{}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--out":
			i++
			f.out = args[i]
		default:
			f.rest = append(f.rest, args[i])
		}
	}
	return f
}

func allPackages() []*asset.Input {
	return []*asset.Input{
		fixtures.Complete(),
		fixtures.MissingTexture(),
		fixtures.Cycle(),
	}
}

func selectPackages(which string) ([]*asset.Input, error) {
	switch which {
	case "", "all":
		return allPackages(), nil
	case "complete":
		return []*asset.Input{fixtures.Complete()}, nil
	case "missing-texture":
		return []*asset.Input{fixtures.MissingTexture()}, nil
	case "cycle":
		return []*asset.Input{fixtures.Cycle()}, nil
	case "duplicate-id":
		return []*asset.Input{fixtures.DuplicateID()}, nil
	default:
		return nil, fmt.Errorf("unknown package %q", which)
	}
}

func cmdBuild(args []string) error {
	f := parseFlags(args)
	if f.out == "" {
		return fmt.Errorf("build requires --out DIR")
	}
	which := "all"
	if len(f.rest) > 0 {
		which = f.rest[0]
	}
	pkgs, err := selectPackages(which)
	if err != nil {
		return err
	}
	for _, in := range pkgs {
		dir := filepath.Join(f.out, in.Name)
		manifest, err := pack.Build(dir, in)
		if err != nil {
			return fmt.Errorf("build %s: %w", in.Name, err)
		}
		fmt.Printf("built %s -> %s (status=%s, diagnostics=%d)\n",
			in.Name, dir, manifest.Status, len(manifest.Diagnostics))
	}
	return nil
}

func cmdVerify(args []string) error {
	if len(args) != 1 {
		usage()
		return fmt.Errorf("verify requires PACKAGE_DIR")
	}
	res, err := pack.Verify(args[0])
	if err != nil {
		if res != nil {
			fmt.Printf("VERIFY FAIL  %s  status=%s\n", res.PackageName, res.Status)
			for _, d := range res.Diagnostics {
				fmt.Printf("    - %s\n", d)
			}
		}
		return err
	}
	fmt.Printf("VERIFY PASS  %s  status=%s\n", res.PackageName, res.Status)
	return nil
}

func cmdVerifyAll(args []string) error {
	f := parseFlags(args)
	if f.out == "" {
		return fmt.Errorf("verify-all requires --out DIR")
	}
	var firstErr error
	for _, in := range allPackages() {
		dir := filepath.Join(f.out, in.Name)
		res, err := pack.Verify(dir)
		switch {
		case err != nil && res != nil:
			fmt.Printf("VERIFY FAIL  %-26s status=%s  (%d diagnostics)\n",
				in.Name, res.Status, len(res.Diagnostics))
			if firstErr == nil {
				firstErr = err
			}
		case err != nil:
			fmt.Printf("VERIFY ERROR %-26s %v\n", in.Name, err)
			if firstErr == nil {
				firstErr = err
			}
		default:
			fmt.Printf("VERIFY PASS  %-26s status=%s\n", in.Name, res.Status)
		}
	}
	return firstErr
}
