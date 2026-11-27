package render

import (
	"image"
	"path/filepath"
)

type ResultOptions struct {
	OutputDir     string
	Width, Height int
	ShadowRes     int
	Samples       int
}

type ResultSet struct {
	Hard   *image.RGBA
	Soft   *image.RGBA
	Motion []*image.RGBA
	Sheet  *image.RGBA
}

func BuildResults(opts ResultOptions) (*ResultSet, error) {
	if opts.Width <= 0 {
		opts.Width = 960
	}
	if opts.Height <= 0 {
		opts.Height = 600
	}
	if opts.ShadowRes <= 0 {
		opts.ShadowRes = 1400
	}
	if opts.Samples <= 0 {
		opts.Samples = 1
	}
	camera := DemoCamera()
	center := V3{0.0, 1.25, 0.0}

	baseScene := DemoScene(2.55)
	baseShadow := NewShadowMap(center, baseScene.LightDir, opts.ShadowRes, 17.5)
	baseShadow.BuildParallel(baseScene)

	hardCfg := DefaultShadowSettings(HardShadow)
	hardCfg.LightRadius = baseScene.LightRadius
	hard := Render(baseScene, camera, baseShadow, RenderConfig{
		Width: opts.Width, Height: opts.Height, Samples: opts.Samples,
		Shadow: hardCfg, FrameSeed: 1,
	})

	softCfg := DefaultShadowSettings(PCSSShadow)
	softCfg.LightRadius = baseScene.LightRadius
	soft := Render(baseScene, camera, baseShadow, RenderConfig{
		Width: opts.Width, Height: opts.Height, Samples: opts.Samples,
		Shadow: softCfg, FrameSeed: 17,
	})

	frameH := opts.Height * 2 / 3
	frameW := frameH * opts.Width / opts.Height
	heights := []float64{0.0, 0.75, 1.65, 2.65}
	motion := make([]*image.RGBA, 0, len(heights))
	motionCamera := MotionCamera()
	for i, height := range heights {
		scene := DemoScene(height)
		shadow := NewShadowMap(center, scene.LightDir, opts.ShadowRes, 17.5)
		shadow.BuildParallel(scene)
		cfg := DefaultShadowSettings(PCSSShadow)
		cfg.LightRadius = scene.LightRadius
		frame := Render(scene, motionCamera, shadow, RenderConfig{
			Width: frameW, Height: frameH, Samples: opts.Samples,
			Shadow: cfg, FrameSeed: uint32(31 + i*13),
		})
		motion = append(motion, frame)
	}
	labelScale := opts.Width / 450
	if labelScale < 1 {
		labelScale = 1
	}
	DrawLabel(hard, "HARD LIGHT", 16, 16, labelScale)
	DrawLabel(hard, "ANALYTIC SHADOW RAYS", 16, opts.Height-(15*labelScale)-16, labelScale)
	DrawLabel(soft, "PCSS SOFT LIGHT", 16, 16, labelScale)
	DrawLabel(soft, "32 BLOCKERS + 64 ROTATED POISSON TAPS",
		16, opts.Height-(15*labelScale)-16, labelScale)
	for i, frame := range motion {
		label := []string{"HEIGHT 0.00 M", "HEIGHT 0.75 M", "HEIGHT 1.65 M", "HEIGHT 2.65 M"}[i]
		DrawLabel(frame, label, 12, 12, 2)
	}
	sheet := Grid(2, 8, Color{0.025, 0.03, 0.035}, motion[0], motion[1], motion[2], motion[3])
	result := &ResultSet{Hard: hard, Soft: soft, Motion: motion, Sheet: sheet}
	if opts.OutputDir != "" {
		if err := result.save(opts.OutputDir); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func (r *ResultSet) save(dir string) error {
	outputs := []struct {
		name string
		img  image.Image
	}{
		{"hard_light.png", r.Hard},
		{"soft_light.png", r.Soft},
		{"occluder_motion.png", r.Sheet},
	}
	for _, out := range outputs {
		if err := SavePNG(filepath.Join(dir, out.name), out.img); err != nil {
			return err
		}
	}
	return nil
}
