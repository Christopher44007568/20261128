package main

import (
	"math"
	"testing"
)

func TestSelectCubeFace(t *testing.T) {
	directions := []Vec3{
		{1, 0, 0},
		{-1, 0, 0},
		{0, 1, 0},
		{0, -1, 0},
		{0, 0, 1},
		{0, 0, -1},
	}
	for want, direction := range directions {
		if got := selectCubeFace(direction); got != want {
			t.Fatalf("selectCubeFace(%v) = %d, want %d", direction, got, want)
		}
	}

	edge := Vec3{1, 1, 0}.Normalize()
	if got := selectCubeFace(edge); got != 0 && got != 2 {
		t.Fatalf("equal X/Y boundary selected face %d", got)
	}
}

func TestCubePixelDirectionRoundTrip(t *testing.T) {
	const size = 17
	for faceIndex := range cubeFaces {
		for y := 1; y < size-1; y += 3 {
			for x := 1; x < size-1; x += 3 {
				direction := cubePixelDirection(faceIndex, x, y, size)
				gotFace, u, v := cubeDirectionUV(direction)
				gotX, gotY := uvToPixel(u, v, size)
				if gotFace != faceIndex || gotX != x || gotY != y {
					t.Fatalf("face %d pixel (%d,%d) round trip = face %d pixel (%d,%d)",
						faceIndex, x, y, gotFace, gotX, gotY)
				}
			}
		}
	}
}

func TestFilteredVisibilityRoutedAcrossFaceSeam(t *testing.T) {
	scene, light := buildScene(false)
	cube := buildCubeMap(scene, light, 32)

	direction := Vec3{1.001, 1, -0.2}.Normalize()
	faceA := selectCubeFace(direction)
	direction = Vec3{0.999, 1, -0.2}.Normalize()
	faceB := selectCubeFace(direction)
	if faceA == faceB {
		t.Fatalf("test direction did not cross a cube face boundary: %d", faceA)
	}

	hit, ok := scene.intersect(light, direction)
	if !ok {
		t.Fatal("cross-seam ray did not hit scene geometry")
	}
	visibility := cube.filteredVisibility(direction, hit.T-0.05)
	if visibility <= 0 {
		t.Fatalf("receiver became fully shadowed at the seam, visibility=%.2f", visibility)
	}

	seamPanel := Vec3{-0.3, 0.9, 0.89}.Sub(light).Normalize()
	panelHit, ok := scene.intersect(light, seamPanel)
	if !ok {
		t.Fatal("cross-face panel was not found from the light")
	}
	panelVisibility := cube.filteredVisibility(seamPanel, panelHit.T-0.04)
	if panelVisibility <= 0 {
		t.Fatalf("cross-face panel lost its shadow, visibility=%.2f", panelVisibility)
	}

	blockingDirection := Vec3{-1, 0, 0}
	blockingHit, ok := scene.intersect(light, blockingDirection)
	if !ok {
		t.Fatal("expected the left wall to block the -X ray")
	}
	visibility = cube.filteredVisibility(blockingDirection, blockingHit.T+0.5)
	if visibility >= 1 {
		t.Fatalf("expected partial/occluded visibility, got %.2f", visibility)
	}
}

func TestLightInsideObjectFallback(t *testing.T) {
	scene, light := buildScene(true)
	if !scene.lightInsideObject(light) {
		t.Fatal("inside-light scene was not detected")
	}

	result, err := render(scene, light, RenderOptions{
		Width:    24,
		Height:   18,
		FaceSize: 8,
		OutDir:   t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Fallback {
		t.Fatal("render did not report the required fallback")
	}
}

func TestNormalRenderOutputs(t *testing.T) {
	scene, light := buildScene(false)
	outDir := t.TempDir()
	result, err := render(scene, light, RenderOptions{
		Width:    32,
		Height:   24,
		FaceSize: 8,
		OutDir:   outDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Fallback {
		t.Fatal("normal scene unexpectedly used fallback")
	}

	for _, name := range []string{
		"indoor_complete.png",
		"single_face_zoom.png",
		"seam_heatmap.png",
		"cube_six_views.png",
	} {
		if !fileExists(outDir + "/" + name) {
			t.Fatalf("missing output %s", name)
		}
	}
}

func TestSeamStressIsFinite(t *testing.T) {
	scene, light := buildScene(false)
	cube := buildCubeMap(scene, light, 12)
	for faceIndex := range cube.Faces {
		stress := cube.seamStress(faceIndex, 0, 0)
		if math.IsNaN(stress) || stress < 0 || stress > 1 {
			t.Fatalf("invalid seam stress %.3f on face %d", stress, faceIndex)
		}
	}
}

func TestRejectsInvalidZoomFace(t *testing.T) {
	scene, light := buildScene(false)
	_, err := render(scene, light, RenderOptions{
		Width:    16,
		Height:   12,
		FaceSize: 8,
		ZoomFace: 6,
		OutDir:   t.TempDir(),
	})
	if err == nil {
		t.Fatal("expected invalid zoom face to be rejected")
	}
}
