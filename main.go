package main

import (
	"flag"
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"motionblur/internal/mathx"
	"motionblur/internal/output"
	"motionblur/internal/render"
	"motionblur/internal/scene"
	"motionblur/internal/temporal"
)

func main() {
	var (
		outDir   = flag.String("out", "out", "output directory")
		width    = flag.Int("width", 480, "frame width")
		height   = flag.Int("height", 270, "frame height")
		frames   = flag.Int("frames", 14, "number of frames to resolve")
		shot     = flag.Int("shot", 9, "frame index exported as the main result")
		shutter  = flag.Float64("shutter", 0.60, "shutter interval in frame units")
		subframe = flag.Int("subframes", 9, "exposure subframe count (odd, at least 3)")
	)
	flag.Parse()

	if *width < 16 || *height < 16 || *frames < 1 || *subframe < 3 || *shutter <= 0 {
		fmt.Fprintln(os.Stderr, "width/height must be >= 16, frames >= 1, subframes >= 3 and shutter > 0")
		os.Exit(2)
	}
	if *shot < 0 {
		*shot = 0
	}
	if *shot >= *frames {
		*shot = *frames - 1
	}

	timeline := scene.DefaultTimeline(*width, *height)
	timeline.ShutterScale = *shutter
	timeline.SubframeCount = scene.NormalizeSubframeCount(*subframe)
	resolver := temporal.NewResolver(*width, *height, temporal.DefaultParams())

	var (
		firstFrame  render.Frame
		firstResult temporal.Result
		shotFrame   render.Frame
		shotResult  temporal.Result
	)
	for frameIndex := 0; frameIndex < *frames; frameIndex++ {
		frame := render.Render(timeline, float64(frameIndex))
		resolved := resolver.Resolve(frame)
		if frameIndex == 0 {
			firstFrame, firstResult = frame, resolved
		}
		if frameIndex == *shot {
			shotFrame, shotResult = frame, resolved
		}
	}

	if err := writeFrame(*outDir, "motion_blur.png", shotFrame, shotResult.Color); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "current_exposure.png", shotFrame, shotFrame.Color); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "front_subframe.png", shotFrame, output.SubframeColor(shotFrame, shotFrame.FrontIndex)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "back_subframe.png", shotFrame, output.SubframeColor(shotFrame, shotFrame.BackIndex)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "static_background.png", shotFrame, output.BackgroundPass(shotFrame, shotResult)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "fast_blades.png", shotFrame, output.BladePass(shotFrame, shotResult)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "disocclusion.png", shotFrame, output.DisocclusionPass(shotFrame, shotResult)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "rejections.png", shotFrame, output.RejectionPass(shotResult)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "velocity_sources.png", shotFrame, output.VelocityPass(shotFrame)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "source_ids.png", shotFrame, output.SourcePass(shotFrame)); err != nil {
		fatal(err)
	}
	if err := writeFrame(*outDir, "first_frame.png", firstFrame, firstResult.Color); err != nil {
		fatal(err)
	}
	if err := output.WriteMask(
		filepath.Join(*outDir, "disocclusion_mask.png"),
		*width, *height, shotResult.Disocclusion,
		color.RGBA{R: 255, G: 32, B: 184, A: 255},
	); err != nil {
		fatal(err)
	}

	report := buildReport(firstResult, shotFrame, shotResult, *frames, *shot, *shutter)
	if err := report.Write(filepath.Join(*outDir, "report.txt")); err != nil {
		fatal(err)
	}

	fmt.Printf("wrote %s\n", *outDir)
	fmt.Printf("shot frame %d, shutter [%.2f, %.2f], disocclusion=%d, source rejects=%d\n",
		*shot, shotFrame.ShutterOpen, shotFrame.ShutterClose,
		report.Disocclusion, report.SourceRejections)
}

func writeFrame(dir, name string, frame render.Frame, pixels []mathx.Vec3) error {
	return output.WriteRGB(filepath.Join(dir, name), frame.Width, frame.Height, pixels)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func buildReport(
	firstResult temporal.Result,
	shotFrame render.Frame,
	shotResult temporal.Result,
	frames, shot int,
	shutter float64,
) output.Report {
	report := output.Report{
		Width:              shotFrame.Width,
		Height:             shotFrame.Height,
		Frames:             frames,
		ShotFrame:          shot,
		ShutterScale:       shutter,
		ShutterOpen:        shotFrame.ShutterOpen,
		ShutterClose:       shotFrame.ShutterClose,
		Subframes:          len(shotFrame.Samples),
		FirstFrameCleared:  firstFrameCleared(firstResult),
		StaticBackground:   output.CountAllSamplesSource(shotFrame, scene.SourceBackground),
		FastBladeRegion:    shotFrame.PixelCount() - output.CountAllSamplesSource(shotFrame, scene.SourceBackground),
		Disocclusion:       shotResult.Stats.Disocclusion,
		TemporalEdges:      shotResult.Stats.TemporalEdges,
		HistoryAccepted:    shotResult.Stats.HistoryAccepted,
		HistoryRejected:    shotFrame.PixelCount() - shotResult.Stats.HistoryAccepted,
		SourceRejections:   shotResult.Stats.SourceRejects,
		DepthRejections:    shotResult.Stats.DepthRejects,
		VelocityRejections: shotResult.Stats.VelocityRejects,
		HighMotionRejects:  shotResult.Stats.HighMotion,
	}
	for _, sample := range shotFrame.Center().Pixels {
		cameraMoving := sample.Velocity.Camera.Length() > 0.5
		objectMoving := sample.Velocity.Object.Length() > 0.5
		if cameraMoving {
			report.CameraMotionPixels++
		}
		if objectMoving {
			report.ObjectMotionPixels++
		}
		if cameraMoving && objectMoving {
			report.BothMotionPixels++
		}
	}
	return report
}

func firstFrameCleared(result temporal.Result) bool {
	if !result.FirstFrame {
		return false
	}
	for i := range result.HistoryUsed {
		if result.HistoryUsed[i] || result.Rejection[i] != temporal.RejectNoHistory {
			return false
		}
	}
	return true
}
