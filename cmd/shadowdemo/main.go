package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"shadowbias/internal/m3"
	"shadowbias/internal/render"
	"shadowbias/internal/scenes"
	"shadowbias/internal/shadow"
)

type variant struct {
	Key, Title, Detail string
	Bias               shadow.BiasConfig
}

type biasJSON struct {
	Constant      float64 `json:"constant"`
	Slope         float64 `json:"slope"`
	Normal        float64 `json:"normal"`
	ReceiverPlane bool    `json:"receiverPlane"`
}

type metric struct {
	Name    string        `json:"name"`
	Bias    biasJSON      `json:"bias"`
	Contact contactMetric `json:"contactPoint"`
	Slope   slopeMetric   `json:"thinWallSlope"`
	Gap     gapMetric     `json:"floatingGap"`
}

type contactMetric struct {
	FloorSelfShadowPixels int     `json:"floorSelfShadowPixels"`
	ContactShadowPixels   int     `json:"contactShadowPixels"`
	ContactShadowRatio    float64 `json:"contactShadowRatio"`
}

type slopeMetric struct {
	RampSelfShadowPixels     int     `json:"rampSelfShadowPixels"`
	WallShadowPixels         int     `json:"wallShadowPixels"`
	ExpectedWallShadowPoints int     `json:"expectedWallShadowPoints"`
	DetectedWallShadowPoints int     `json:"detectedWallShadowPoints"`
	WallShadowCoverage       float64 `json:"wallShadowCoverage"`
}

type gapMetric struct {
	ExpectedPoints   int     `json:"expectedPoints"`
	DetectedPoints   int     `json:"detectedPoints"`
	DetectedFraction float64 `json:"detectedFraction"`
}

type report struct {
	GeneratedAt string     `json:"generatedAt"`
	Engine      string     `json:"engine"`
	Resolution  [2]int     `json:"resolution"`
	Variants    []metric   `json:"variants"`
	Validation  validation `json:"validation"`
}

type validation struct {
	ThinWallAndSlope passCheck `json:"thinWallAndSlope"`
	FloatingGap      passCheck `json:"floatingGap"`
}

type passCheck struct {
	Passed   bool     `json:"passed"`
	Criteria []string `json:"criteria"`
}

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	if err := run(*outDir); err != nil {
		fatal(err)
	}
}

func run(outDir string) error {
	variants := []variant{
		{
			Key: "none", Title: "NO BIAS",
			Detail: "C=0.0000 S=0.00 N=0.000 PLANE=OFF",
			Bias:   shadow.BiasConfig{Name: "none"},
		},
		{
			Key: "constant", Title: "CONSTANT DETACH",
			Detail: "C=0.7200 S=0.00 N=0.000 PLANE=OFF",
			Bias:   shadow.BiasConfig{Name: "constant", Constant: .72},
		},
		{
			Key: "slope_normal", Title: "SLOPE + NORMAL",
			Detail: "C=0.0004 S=1.10 N=0.012 PLANE=OFF",
			Bias:   shadow.BiasConfig{Name: "slope_normal", Constant: .0004, Slope: 1.1, Normal: .012},
		},
		{
			Key: "receiver_plane", Title: "RECEIVER PLANE",
			Detail: "C=0.0004 S=0.55 N=0.006 PLANE=ON",
			Bias:   shadow.BiasConfig{Name: "receiver_plane", Constant: .0004, Slope: .55, Normal: .006, ReceiverPlane: true},
		},
	}
	overbias := variant{
		Key: "overbias", Title: "OVER-BIAS",
		Detail: "C=0.2600 S=0.00 N=0.000 PLANE=OFF",
		Bias:   shadow.BiasConfig{Name: "overbias", Constant: .26},
	}
	const w, h = 384, 256
	contactDef := scenes.Contact(w, h*3/4)
	slopeDef := scenes.WallAndSlope(w, h*3/4)
	gapDef := scenes.FloatingGap(w, h*3/4)
	contactR := render.New(contactDef.Mesh, withCameraSize(contactDef.Camera, w, h), contactDef.Light, render.Options{ShadowSize: 640})
	slopeR := render.New(slopeDef.Mesh, withCameraSize(slopeDef.Camera, w, h), slopeDef.Light, render.Options{ShadowSize: 640})
	gapR := render.New(gapDef.Mesh, withCameraSize(gapDef.Camera, w, h), gapDef.Light, render.Options{ShadowSize: 640})

	var metrics []metric
	contactFrames := make([]render.Frame, 0, len(variants))
	stripeFrames := make([]render.Frame, 0, len(variants))
	for _, v := range variants {
		contactFrame := contactR.Render(render.Options{
			Bias: v.Bias, ShadowSize: 640, StripeTarget: contactDef.Floor,
		})
		stripeFrame := slopeR.Render(render.Options{
			Bias: v.Bias, ShadowSize: 640, StripeTarget: slopeDef.Target, StripeView: true,
		})
		gapFrame := gapR.Render(render.Options{
			Bias: v.Bias, ShadowSize: 640, StripeTarget: gapDef.Floor,
		})
		shadedSlope := slopeR.Render(render.Options{
			Bias: v.Bias, ShadowSize: 640, StripeTarget: slopeDef.Target,
		})
		contactFrames = append(contactFrames, contactFrame)
		stripeFrames = append(stripeFrames, stripeFrame)
		metrics = append(metrics, measure(v, contactFrame, stripeFrame, slopeR, slopeDef, gapR, gapDef, contactDef))
		if err := savePNG(filepath.Join(outDir, "contact_"+v.Key+".png"), contactFrame.Image); err != nil {
			return err
		}
		if err := savePNG(filepath.Join(outDir, "stripe_"+v.Key+".png"), stripeFrame.Image); err != nil {
			return err
		}
		if err := savePNG(filepath.Join(outDir, "thin_wall_slope_"+v.Key+".png"), shadedSlope.Image); err != nil {
			return err
		}
		if err := savePNG(filepath.Join(outDir, "floating_gap_"+v.Key+".png"), gapFrame.Image); err != nil {
			return err
		}
	}

	overFrame := gapR.Render(render.Options{Bias: overbias.Bias, ShadowSize: 640, StripeTarget: gapDef.Floor})
	overSlope := slopeR.Render(render.Options{Bias: overbias.Bias, ShadowSize: 640, StripeTarget: slopeDef.Target, StripeView: true})
	overContact := contactR.Render(render.Options{Bias: overbias.Bias, ShadowSize: 640, StripeTarget: contactDef.Floor})
	overMetric := measure(overbias, overContact, overSlope, slopeR, slopeDef, gapR, gapDef, contactDef)
	overShadedSlope := slopeR.Render(render.Options{Bias: overbias.Bias, ShadowSize: 640, StripeTarget: slopeDef.Target})
	metrics = append(metrics, overMetric)
	if err := savePNG(filepath.Join(outDir, "contact_overbias.png"), overContact.Image); err != nil {
		return err
	}
	if err := savePNG(filepath.Join(outDir, "stripe_overbias.png"), overSlope.Image); err != nil {
		return err
	}
	if err := savePNG(filepath.Join(outDir, "thin_wall_slope_overbias.png"), overShadedSlope.Image); err != nil {
		return err
	}
	if err := savePNG(filepath.Join(outDir, "floating_gap_overbias.png"), overFrame.Image); err != nil {
		return err
	}

	fullSlope := stripeFrames[len(stripeFrames)-1]
	noneSlope := stripeFrames[0]
	noneGap := gapR.Render(render.Options{Bias: variants[0].Bias, ShadowSize: 640, StripeTarget: gapDef.Floor})
	fullGap := gapR.Render(render.Options{Bias: variants[3].Bias, ShadowSize: 640, StripeTarget: gapDef.Floor})
	if err := writeSheets(outDir, variants, contactFrames, stripeFrames, fullSlope, noneSlope, fullGap, noneGap, overFrame); err != nil {
		return err
	}

	full := metrics[3]
	validation := validation{
		ThinWallAndSlope: passCheck{
			Passed: full.Slope.RampSelfShadowPixels == 0 && full.Slope.WallShadowCoverage >= .90,
			Criteria: []string{
				"receiver-plane variant has zero ramp self-shadow pixels",
				"thin-wall cast shadow covers at least 90% of analytically expected ramp points",
			},
		},
		FloatingGap: passCheck{
			Passed: full.Gap.DetectedFraction >= .90 && metrics[len(metrics)-1].Gap.DetectedFraction < .10,
			Criteria: []string{
				"adaptive variant retains at least 90% of analytically expected gap shadow",
				"over-bias variant erases almost all gap shadow",
			},
		},
	}
	rep := report{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Engine:      "Go stdlib software rasterizer; orthographic direction-light shadow map",
		Resolution:  [2]int{w, h},
		Variants:    metrics,
		Validation:  validation,
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(outDir, "report.json"), data, 0o644)
}

func measure(v variant, contactFrame, slopeFrame render.Frame, slopeR *render.Renderer, slopeDef scenes.Definition, gapR *render.Renderer, gapDef, contactDef scenes.Definition) metric {
	m := metric{
		Name: v.Key,
		Bias: biasJSON{v.Bias.Constant, v.Bias.Slope, v.Bias.Normal, v.Bias.ReceiverPlane},
	}
	roiVisible, roiShadow := 0, 0
	for _, p := range contactFrame.Pixels {
		if p.Object == contactDef.Floor && p.SelfShadow {
			m.Contact.FloorSelfShadowPixels++
		}
		if p.Object == contactDef.Floor && p.P.X*p.P.X+p.P.Z*p.P.Z <= .24*.24 {
			roiVisible++
			if p.CastShadow {
				roiShadow++
			}
		}
	}
	m.Contact.ContactShadowPixels = roiShadow
	if roiVisible > 0 {
		m.Contact.ContactShadowRatio = float64(roiShadow) / float64(roiVisible)
	}
	for _, p := range slopeFrame.Pixels {
		if p.Object != 2 {
			continue
		}
		if p.SelfShadow {
			m.Slope.RampSelfShadowPixels++
		}
		if p.CastShadow && p.BlockerObject == 1 {
			m.Slope.WallShadowPixels++
		}
	}
	wallExpected, wallDetected := wallCoverage(slopeR, slopeDef, v.Bias)
	m.Slope.ExpectedWallShadowPoints = wallExpected
	m.Slope.DetectedWallShadowPoints = wallDetected
	if wallExpected > 0 {
		m.Slope.WallShadowCoverage = float64(wallDetected) / float64(wallExpected)
	}
	m.Gap = gapCoverage(gapR, gapDef, v.Bias)
	return m
}

func wallCoverage(r *render.Renderer, def scenes.Definition, cfg shadow.BiasConfig) (int, int) {
	expected, detected := 0, 0
	normal := scenes.RampNormal()
	for iz := 0; iz < 48; iz++ {
		z := -0.94 + float64(iz)*.04
		for ix := 0; ix < 49; ix++ {
			x := -.14 + float64(ix)*.04
			p := scenes.RampPoint(x, z).Add(normal.Mul(.0015))
			ray := m3.Ray{Origin: p, Dir: def.Light.TowardLight}
			hit, ok := def.Mesh.Intersect(ray)
			if !ok || def.Mesh.Triangles[hit.Index].Object != scenes.SlopeWall {
				continue
			}
			expected++
			if r.Map.Query(def.Light, p, normal, scenes.SlopeRamp, cfg).Shadowed {
				detected++
			}
		}
	}
	return expected, detected
}

func gapCoverage(r *render.Renderer, def scenes.Definition, cfg shadow.BiasConfig) gapMetric {
	var m gapMetric
	up := m3.V(0, 1, 0)
	for iz := -10; iz <= 10; iz++ {
		for ix := -10; ix <= 10; ix++ {
			p := m3.V(float64(ix)*.1, .001, float64(iz)*.1)
			ray := m3.Ray{Origin: p, Dir: def.Light.TowardLight}
			hit, ok := def.Mesh.Intersect(ray)
			if !ok || def.Mesh.Triangles[hit.Index].Object != scenes.GapSlab {
				continue
			}
			m.ExpectedPoints++
			if r.Map.Query(def.Light, p, up, def.Floor, cfg).Shadowed {
				m.DetectedPoints++
			}
		}
	}
	if m.ExpectedPoints > 0 {
		m.DetectedFraction = float64(m.DetectedPoints) / float64(m.ExpectedPoints)
	}
	return m
}

func withCameraSize(c render.Camera, w, h int) render.Camera {
	c.Width, c.Height = w, h
	return c
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "shadowdemo:", err)
	os.Exit(1)
}
