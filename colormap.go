package main

import "math"

// viridisStops approximates the perceptually uniform Viridis colormap.
var viridisStops = []Vec3{
	{0.267, 0.005, 0.329}, // dark purple
	{0.230, 0.322, 0.546}, // blue
	{0.128, 0.567, 0.551}, // teal
	{0.369, 0.789, 0.383}, // green
	{0.993, 0.906, 0.144}, // yellow
}

func viridis(t float64) Vec3 {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	pos := t * float64(len(viridisStops)-1)
	i := int(math.Floor(pos))
	if i >= len(viridisStops)-1 {
		return viridisStops[len(viridisStops)-1]
	}
	return Lerp(viridisStops[i], viridisStops[i+1], pos-float64(i))
}

// DepthRange is fixed for the whole run so channel switching never rescales.
const (
	DepthNear = 3.0
	DepthFar  = 16.0
)

func depthColor(z float64) Vec3 {
	t := (z - DepthNear) / (DepthFar - DepthNear)
	return viridis(1 - t) // near = bright yellow, far = dark purple
}

// Categorical palette for material IDs (high-contrast, colorblind-aware).
var matPalette = []Vec3{
	{0.10, 0.10, 0.10}, // 0 none / sky
	{0.90, 0.60, 0.00}, // 1 ground   orange
	{0.00, 0.45, 0.70}, // 2 cube     blue
	{0.85, 0.35, 0.65}, // 3 sphere   pink
	{0.00, 0.62, 0.45}, // 4 pillar   teal
	{0.95, 0.90, 0.25}, // 5 pane     yellow
}

func matColor(id uint8) Vec3 {
	if int(id) < len(matPalette) {
		return matPalette[id]
	}
	return Vec3{1, 0, 1}
}

var passPalette = []Vec3{
	{0.15, 0.15, 0.20}, // 0 sky
	{0.20, 0.75, 0.30}, // 1 opaque
	{0.95, 0.45, 0.10}, // 2 transparent
}

var passNames = []string{"SKY", "OPAQUE", "TRANSPARENT"}

var boundaryColor = Vec3{1, 0, 1} // magenta outlines

// normalColor maps world normal [-1,1] -> RGB [0,1].
func normalColor(n Vec3) Vec3 {
	return Vec3{n.X*0.5 + 0.5, n.Y*0.5 + 0.5, n.Z*0.5 + 0.5}
}
