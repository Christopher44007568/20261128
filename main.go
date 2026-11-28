package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	outDir := flag.String("out", "out", "output directory")
	width := flag.Int("w", 640, "frame width")
	height := flag.Int("h", 480, "frame height")
	channel := flag.String("channel", "", "single channel: beauty|depth|normal|material|pass")
	overlay := flag.String("overlay", "", "comma-separated channels to stack over beauty")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}

	// One camera for the whole run: every channel and overlay derives from
	// the same frame, so switching views can never move the camera.
	cam := NewCamera(
		Vec3{6.5, 4.2, 8.5},
		Vec3{0, 1.1, -0.4},
		Vec3{0, 1, 0},
		50, 0.1, 100,
	)
	frame := Render(cam, BuildScene(false), *width, *height)

	save := func(name string, c *Canvas) {
		p := filepath.Join(*outDir, name)
		if err := c.SavePNG(p); err != nil {
			fatal(err)
		}
		fmt.Println("wrote", p)
	}

	if *channel != "" {
		runChannel(frame, Channel(*channel), save)
		return
	}
	if *overlay != "" {
		var chans []Channel
		for _, s := range strings.Split(*overlay, ",") {
			chans = append(chans, Channel(strings.TrimSpace(s)))
		}
		save("overlay.png", Overlay(frame, chans))
		return
	}
	runSuite(frame, cam, *width, *height, save)
}

func runChannel(frame *Frame, ch Channel, save func(string, *Canvas)) {
	view := View(frame, ch)
	leg := Legend(ch, view.W)
	full := NewCanvas(view.W, view.H+leg.H+20, Vec3{0.1, 0.1, 0.1})
	drawText(full, 4, 6, 1, "CHANNEL: "+upper(string(ch)), Vec3{1, 1, 1})
	full.Blit(view, 0, 20)
	full.Blit(leg, 0, 20+view.H)
	save("channel_"+string(ch)+".png", full)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
