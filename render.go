package main

import (
	"errors"
	"image"
	"image/color"
	"math"
)

type RenderOptions struct {
	Width    int
	Height   int
	FaceSize int
	ZoomFace int
	OutDir   string
}

type RenderResult struct {
	Fallback bool
}

func render(scene *Scene, light Vec3, options RenderOptions) (RenderResult, error) {
	if options.ZoomFace < 0 || options.ZoomFace >= len(cubeFaces) {
		return RenderResult{}, errors.New("zoom face must be in [0,5]")
	}
	fallback := scene.lightInsideObject(light)
	var cube CubeMap
	if !fallback {
		cube = buildCubeMap(scene, light, options.FaceSize)
	}

	room := renderRoom(scene, light, cube, options, fallback)
	if err := writePNG(options.OutDir+"/indoor_complete.png", room); err != nil {
		return RenderResult{}, err
	}

	if fallback {
		image := image.NewRGBA(image.Rect(0, 0, options.Width, options.Height))
		fillRect(image, 0, 0, options.Width, options.Height, color.RGBA{42, 25, 8, 255})
		drawWarning(image, "FALLBACK LIGHT INSIDE")
		if err := writePNG(options.OutDir+"/cube_six_views.png", image); err != nil {
			return RenderResult{}, err
		}
		if err := writePNG(options.OutDir+"/single_face_zoom.png", image); err != nil {
			return RenderResult{}, err
		}
		if err := writePNG(options.OutDir+"/seam_heatmap.png", image); err != nil {
			return RenderResult{}, err
		}
		return RenderResult{Fallback: true}, nil
	}

	atlas := renderCubeAtlas(cube, options.Height)
	if err := writePNG(options.OutDir+"/cube_six_views.png", atlas); err != nil {
		return RenderResult{}, err
	}

	faceView := renderFaceZoom(cube, options.ZoomFace, options.Height)
	if err := writePNG(options.OutDir+"/single_face_zoom.png", faceView); err != nil {
		return RenderResult{}, err
	}

	heatmap := renderSeamHeatmap(cube, options.Height)
	if err := writePNG(options.OutDir+"/seam_heatmap.png", heatmap); err != nil {
		return RenderResult{}, err
	}

	return RenderResult{Fallback: false}, nil
}

func renderRoom(scene *Scene, light Vec3, cube CubeMap, options RenderOptions, fallback bool) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, options.Width, options.Height))
	cameraOrigin := Vec3{0, -2.6, 4.1}
	forward := Vec3{0, 0.45, -4.1}.Normalize()
	right := Vec3{1, 0, 0}
	up := right.Cross(forward).Normalize()
	aspect := float64(options.Width) / float64(options.Height)

	for y := 0; y < options.Height; y += 1 {
		for x := 0; x < options.Width; x += 1 {
			px := (2*(float64(x)+0.5)/float64(options.Width) - 1) * aspect * 0.72
			py := (1 - 2*(float64(y)+0.5)/float64(options.Height)) * 0.72
			direction := forward.Add(right.Scale(px)).Add(up.Scale(py)).Normalize()
			img.Set(x, y, shadeRay(scene, light, cube, cameraOrigin, direction, fallback))
		}
	}
	if fallback {
		drawFallbackFrame(img)
		drawWarning(img, "FALLBACK LIGHT INSIDE")
	}
	return img
}

func shadeRay(scene *Scene, light Vec3, cube CubeMap, origin, direction Vec3, fallback bool) color.Color {
	hit, ok := scene.intersect(origin, direction)
	if !ok {
		return color.RGBA{8, 10, 14, 255}
	}

	toLight := light.Sub(hit.Point)
	lightDistance := toLight.Length()
	lightDirection := toLight.Scale(1 / lightDistance)
	ambient := hit.Material.Color.Scale(0.13)
	if fallback {
		diffuse := hit.Material.Color.Scale(0.75)
		return encodeColor(ambient.Add(diffuse))
	}

	visibility := cube.filteredVisibility(lightDirection, lightDistance)
	diffuseAmount := math.Max(0, hit.Normal.Dot(lightDirection)) * visibility
	viewDirection := origin.Sub(hit.Point).Normalize()
	halfVector := lightDirection.Add(viewDirection).Normalize()
	specularAmount := math.Pow(math.Max(0, hit.Normal.Dot(halfVector)), 32) *
		hit.Material.Specular * visibility

	attenuation := 1 / (1 + 0.055*lightDistance + 0.018*lightDistance*lightDistance)
	diffuse := hit.Material.Color.Scale(diffuseAmount * 0.95 * attenuation)
	specular := Vec3{1, 0.96, 0.88}.Scale(specularAmount * attenuation)
	return encodeColor(ambient.Add(diffuse).Add(specular))
}

func encodeColor(value Vec3) color.RGBA {
	return color.RGBA{
		R: uint8(math.Round(255 * clampFloat(math.Pow(value.X, 1/2.2), 0, 1))),
		G: uint8(math.Round(255 * clampFloat(math.Pow(value.Y, 1/2.2), 0, 1))),
		B: uint8(math.Round(255 * clampFloat(math.Pow(value.Z, 1/2.2), 0, 1))),
		A: 255,
	}
}
