package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"occlusiondemo/internal/app"
)

func main() {
	cfg := app.DefaultConfig()
	flag.IntVar(&cfg.Width, "width", cfg.Width, "render width in pixels")
	flag.IntVar(&cfg.Height, "height", cfg.Height, "render height in pixels")
	flag.IntVar(&cfg.Frames, "frames", cfg.Frames, "number of simulated frames")
	flag.StringVar(&cfg.OutDir, "out", cfg.OutDir, "directory for PNG and metrics output")
	flag.BoolVar(&cfg.Save, "save", cfg.Save, "write PNG and metrics output")
	flag.Parse()

	result, err := app.Run(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "occlusion demo:", err)
		os.Exit(1)
	}
	encoded, _ := json.MarshalIndent(result.Final.Stats, "", "  ")
	fmt.Println(string(encoded))
	if cfg.Save {
		fmt.Printf("images written to %s\n", cfg.OutDir)
	}
}
