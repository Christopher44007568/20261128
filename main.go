package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	width := flag.Int("width", 360, "room view width in pixels")
	height := flag.Int("height", 270, "room view height in pixels")
	faceSize := flag.Int("face", 64, "shadow map size per cube face")
	outDir := flag.String("out", "output", "output directory")
	inside := flag.Bool("inside", false, "place the point light inside a solid object to exercise fallback")
	zoomFace := flag.Int("zoom-face", 0, "cube face to enlarge: 0=+X 1=-X 2=+Y 3=-Y 4=+Z 5=-Z")
	flag.Parse()
	if *zoomFace < 0 || *zoomFace >= len(cubeFaces) {
		fmt.Fprintf(os.Stderr, "zoom-face must be in [0,%d]\n", len(cubeFaces)-1)
		os.Exit(2)
	}

	scene, light := buildScene(*inside)
	result, err := render(scene, light, RenderOptions{
		Width:    *width,
		Height:   *height,
		FaceSize: *faceSize,
		ZoomFace: *zoomFace,
		OutDir:   *outDir,
	})
	if err != nil {
		panic(err)
	}

	if result.Fallback {
		fmt.Printf("fallback=on reason=light_inside_object output=%s\n", *outDir)
	} else {
		fmt.Printf("fallback=off cube_faces=6 face_size=%d output=%s\n", *faceSize, *outDir)
	}
}
