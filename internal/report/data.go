package report

import (
	"image/color"

	"rocklod/internal/geom"
	"rocklod/internal/render"
	"rocklod/internal/rock"
)

type LODMetric struct {
	Level            int
	Name             string
	CameraRatio      float64
	Vertices         int
	Triangles        int
	SphereRadius     float64
	SphereCenter     geom.Vec3
	GroundClearance  float64
	ContactAnchor    geom.Vec3
	ContactOffset    float64
	Silhouette       render.SilhouetteDiff
	SilhouetteWidth  int
	SilhouetteHeight int
}

type Data struct {
	Set         *rock.Set
	Selector    *rock.Selector
	Metrics     []LODMetric
	Silhouettes []render.Mask
	Light       geom.Vec3
}

var (
	colBGTop   = color.RGBA{R: 8, G: 13, B: 17, A: 255}
	colBGBot   = color.RGBA{R: 18, G: 24, B: 28, A: 255}
	colCard    = color.RGBA{R: 16, G: 23, B: 28, A: 255}
	colCardHot = color.RGBA{R: 20, G: 29, B: 34, A: 255}
	colLine    = color.RGBA{R: 70, G: 88, B: 93, A: 255}
	colText    = color.RGBA{R: 224, G: 226, B: 218, A: 255}
	colMuted   = color.RGBA{R: 128, G: 143, B: 143, A: 255}
	colGold    = color.RGBA{R: 230, G: 190, B: 104, A: 255}
	colCyan    = color.RGBA{R: 89, G: 207, B: 224, A: 255}
	colPink    = color.RGBA{R: 229, G: 94, B: 151, A: 255}
)

func levelColor(level int) color.RGBA {
	switch level {
	case 0:
		return colGold
	case 1:
		return colCyan
	default:
		return colPink
	}
}
