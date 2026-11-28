package output

import (
	"fmt"
	"os"
	"path/filepath"
)

type Report struct {
	Width              int
	Height             int
	Frames             int
	ShotFrame          int
	ShutterScale       float64
	ShutterOpen        float64
	ShutterClose       float64
	Subframes          int
	FirstFrameCleared  bool
	StaticBackground   int
	FastBladeRegion    int
	Disocclusion       int
	TemporalEdges      int
	HistoryAccepted    int
	HistoryRejected    int
	SourceRejections   int
	DepthRejections    int
	VelocityRejections int
	HighMotionRejects  int
	CameraMotionPixels int
	ObjectMotionPixels int
	BothMotionPixels   int
}

func (r Report) Write(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(
		"size=%dx%d\n"+
			"frames=%d\nshot_frame=%d\n"+
			"shutter_scale=%.4f\nshutter_open=%.4f\nshutter_close=%.4f\nsubframes=%d\n"+
			"first_frame_cleared=%t\n"+
			"static_background_pixels=%d\nfast_blade_region_pixels=%d\n"+
			"disocclusion_pixels=%d\ntemporal_edge_pixels=%d\n"+
			"history_accepted=%d\nhistory_rejected=%d\n"+
			"source_rejections=%d\ndepth_rejections=%d\nvelocity_rejections=%d\nhigh_motion_rejections=%d\n"+
			"camera_motion_pixels=%d\nobject_motion_pixels=%d\nboth_motion_pixels=%d\n",
		r.Width, r.Height,
		r.Frames, r.ShotFrame,
		r.ShutterScale, r.ShutterOpen, r.ShutterClose, r.Subframes,
		r.FirstFrameCleared,
		r.StaticBackground, r.FastBladeRegion,
		r.Disocclusion, r.TemporalEdges,
		r.HistoryAccepted, r.HistoryRejected,
		r.SourceRejections, r.DepthRejections, r.VelocityRejections, r.HighMotionRejects,
		r.CameraMotionPixels, r.ObjectMotionPixels, r.BothMotionPixels,
	)
	return os.WriteFile(path, []byte(content), 0o644)
}
