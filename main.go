package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"replaydemo/internal/replay"
)

func main() {
	frameMilliseconds := flag.Int("frame-ms", 100, "fixed virtual presentation interval")
	frameCount := flag.Int("frames", 20, "number of frame snapshots per pass")
	flag.Parse()

	frameInterval := time.Duration(*frameMilliseconds) * time.Millisecond
	commands := replay.DemoCommands()

	first, err := replay.Play(commands, frameInterval, *frameCount)
	if err != nil {
		log.Fatalf("first replay: %v", err)
	}
	second, err := replay.Play(commands, frameInterval, *frameCount)
	if err != nil {
		log.Fatalf("second replay: %v", err)
	}

	var output strings.Builder
	fmt.Fprintf(&output, "Deterministic replay\n")
	fmt.Fprintf(&output, "Frame interval: %s (fixed; never derived from wall-clock time)\n", replay.FormatDuration(frameInterval))
	fmt.Fprintf(&output, "Frames per pass: %d\n", *frameCount)
	fmt.Fprintf(&output, "Semantics: due commands run at the next recorded frame; pause freezes scene time; speed changes scene time per frame; duplicate IDs are ignored.\n")
	fmt.Fprintf(&output, "\nCommand submissions\n")
	output.WriteString(replay.RenderSubmissions(first.Submissions))

	fmt.Fprintf(&output, "\n===== PASS 1 =====\n")
	output.WriteString(replay.RenderPass(first))
	fmt.Fprintf(&output, "\n===== PASS 2 =====\n")
	output.WriteString(replay.RenderPass(second))

	fmt.Fprintf(&output, "\n===== VERIFICATION =====\n")
	if err := replay.CompareResults(first, second); err != nil {
		fmt.Fprintf(&output, "FAIL: %v\n", err)
		os.Stdout.WriteString(output.String())
		os.Exit(1)
	}
	fmt.Fprintf(&output, "IDENTICAL: %d frame snapshots, %d timeline events, and %d submissions match across both passes.\n",
		len(first.Snapshots), len(first.Timeline), len(first.Submissions))

	os.Stdout.WriteString(output.String())
}
