package main

import (
	"flag"
	"fmt"
	"os"

	"pfmtool/cli"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "demo":
		fs := flag.NewFlagSet("demo", flag.ExitOnError)
		out := fs.String("out", "out", "output directory")
		_ = fs.Parse(os.Args[2:])
		if err := cli.RunDemo(*out); err != nil {
			fatal(err)
		}
	case "info":
		fs := flag.NewFlagSet("info", flag.ExitOnError)
		_ = fs.Parse(os.Args[2:])
		if fs.NArg() != 1 {
			fatal(fmt.Errorf("usage: pfmtool info file.pfm"))
		}
		if err := cli.RunInfo(fs.Arg(0)); err != nil {
			fatal(err)
		}
	case "render":
		file, out, trust, err := parseRenderArgs(os.Args[2:])
		if err != nil {
			fatal(err)
		}
		if err := cli.RunRender(file, out, trust); err != nil {
			fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func parseRenderArgs(args []string) (file, out string, trust bool, err error) {
	out = "render.png"
	var positionals []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-out":
			if i+1 >= len(args) {
				return "", "", false, fmt.Errorf("render: -out needs a value")
			}
			out = args[i+1]
			i++
		case "-trust-header":
			trust = true
		default:
			positionals = append(positionals, args[i])
		}
	}
	if len(positionals) != 1 {
		return "", "", false, fmt.Errorf("usage: pfmtool render [-out x.png] [-trust-header] file.pfm")
	}
	return positionals[0], out, trust, nil
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: pfmtool [demo -out DIR | info FILE.pfm | render [-out x.png] FILE.pfm]")
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "pfmtool:", err)
	os.Exit(1)
}
