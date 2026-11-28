package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"time"

	"taa/internal/mathutil"
	"taa/internal/pngio"
	"taa/internal/renderer"
	"taa/internal/scene"
	"taa/internal/taa"
)

func main() {
	width := flag.Int("width", 640, "output width")
	height := flag.Int("height", 360, "output height")
	frames := flag.Int("frames", 84, "total demo frames")
	capture := flag.Int("capture", 18, "frame to export as the four main images")
	outDir := flag.String("out", "out", "output directory")
	sequence := flag.Bool("sequence", false, "also export every frame")
	flag.Parse()

	if *width < 16 || *height < 16 || *frames < 1 {
		log.Fatal("width and height must be at least 16; frames must be positive")
	}
	if *capture < 0 || *capture >= *frames {
		log.Fatalf("capture must be in [0,%d)", *frames)
	}
	if err := run(*width, *height, *frames, *capture, *outDir, *sequence); err != nil {
		log.Fatal(err)
	}
}

func run(width, height, frames, capture int, outDir string, sequence bool) error {
	aspect := float64(width) / float64(height)
	resolver := taa.NewResolver(width, height, taa.DefaultParams())
	previous := scene.DemoTimeline(0)
	previous = withAspect(previous, aspect)
	start := time.Now()

	for frame := 0; frame < frames; frame++ {
		current := scene.DemoTimeline(frame)
		current = withAspect(current, aspect)
		jitterX, jitterY := mathutil.Jitter(frame)
		buffer := renderer.Render(current, previous, width, height, jitterX, jitterY)
		result := resolver.Resolve(buffer)

		if frame == capture {
			if err := writeMainImages(outDir, width, height, buffer, result); err != nil {
				return err
			}
		}
		if sequence {
			if err := writeSequenceFrame(outDir, frame, width, height, buffer, result); err != nil {
				return err
			}
		}
		if frame == frames-1 {
			if err := pngio.WriteLinear(
				filepath.Join(outDir, "settled_final.png"),
				width, height, result.Final,
			); err != nil {
				return err
			}
		}
		previous = current
	}

	fmt.Printf("rendered %d frames at %dx%d in %s\n", frames, width, height, time.Since(start).Round(time.Millisecond))
	fmt.Printf("main images: %s\n", outDir)
	return nil
}

func writeMainImages(
	outDir string,
	width, height int,
	buffer renderer.Buffer,
	result taa.Result,
) error {
	paths := []struct {
		name string
		fn   func(string) error
	}{
		{"current.png", func(p string) error { return pngio.WriteLinear(p, width, height, buffer.Color) }},
		{"history.png", func(p string) error { return pngio.WriteLinear(p, width, height, result.RawHistory) }},
		{"final.png", func(p string) error { return pngio.WriteLinear(p, width, height, result.Final) }},
		{"rejection_mask.png", func(p string) error {
			mask := make([]uint8, len(result.Rejection))
			for i, reason := range result.Rejection {
				if reason.Rejected() {
					mask[i] = 255
				}
			}
			return pngio.WriteGray(p, width, height, mask)
		}},
		{"rejection_reasons.png", func(p string) error {
			colors := make([]mathutil.Vec3, len(result.Rejection))
			for i, reason := range result.Rejection {
				colors[i] = reason.DebugColor()
			}
			return pngio.WriteMaskColors(p, width, height, colors)
		}},
	}
	for _, item := range paths {
		path := filepath.Join(outDir, item.name)
		if err := item.fn(path); err != nil {
			return fmt.Errorf("%s: %w", item.name, err)
		}
	}
	return nil
}

func writeSequenceFrame(
	outDir string,
	frame, width, height int,
	buffer renderer.Buffer,
	result taa.Result,
) error {
	dir := filepath.Join(outDir, "sequence")
	prefix := fmt.Sprintf("frame_%03d", frame)
	if err := pngio.WriteLinear(filepath.Join(dir, prefix+"_current.png"), width, height, buffer.Color); err != nil {
		return err
	}
	if err := pngio.WriteLinear(filepath.Join(dir, prefix+"_history.png"), width, height, result.RawHistory); err != nil {
		return err
	}
	if err := pngio.WriteLinear(filepath.Join(dir, prefix+"_final.png"), width, height, result.Final); err != nil {
		return err
	}
	mask := make([]uint8, len(result.Rejection))
	for i, reason := range result.Rejection {
		if reason.Rejected() {
			mask[i] = 255
		}
	}
	return pngio.WriteGray(filepath.Join(dir, prefix+"_mask.png"), width, height, mask)
}

func withAspect(s scene.Scene, aspect float64) scene.Scene {
	fov := 2 * math.Atan(s.Camera.TanHalfFOV) * 180 / math.Pi
	s.Camera = scene.NewCamera(s.Camera.Position, s.Camera.Position.Add(s.Camera.Forward), fov, aspect)
	return s
}
