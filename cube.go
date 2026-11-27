package main

import "math"

type CubeFace struct {
	Name  string
	Axis  Vec3
	Right Vec3
	Up    Vec3
}

type CubeMap struct {
	Size  int
	Faces [6][]float64
}

var cubeFaces = [6]CubeFace{
	{Name: "+X", Axis: Vec3{1, 0, 0}, Right: Vec3{0, 0, -1}, Up: Vec3{0, 1, 0}},
	{Name: "-X", Axis: Vec3{-1, 0, 0}, Right: Vec3{0, 0, 1}, Up: Vec3{0, 1, 0}},
	{Name: "+Y", Axis: Vec3{0, 1, 0}, Right: Vec3{1, 0, 0}, Up: Vec3{0, 0, -1}},
	{Name: "-Y", Axis: Vec3{0, -1, 0}, Right: Vec3{1, 0, 0}, Up: Vec3{0, 0, 1}},
	{Name: "+Z", Axis: Vec3{0, 0, 1}, Right: Vec3{1, 0, 0}, Up: Vec3{0, 1, 0}},
	{Name: "-Z", Axis: Vec3{0, 0, -1}, Right: Vec3{-1, 0, 0}, Up: Vec3{0, 1, 0}},
}

func buildCubeMap(scene *Scene, light Vec3, size int) CubeMap {
	cube := CubeMap{Size: size}
	for faceIndex := range cubeFaces {
		cube.Faces[faceIndex] = make([]float64, size*size)
		for y := 0; y < size; y += 1 {
			for x := 0; x < size; x += 1 {
				direction := cubePixelDirection(faceIndex, x, y, size)
				hit, ok := scene.intersect(light, direction)
				if ok {
					cube.Faces[faceIndex][y*size+x] = hit.T
				} else {
					cube.Faces[faceIndex][y*size+x] = math.Inf(1)
				}
			}
		}
	}
	return cube
}

func cubePixelDirection(faceIndex, x, y, size int) Vec3 {
	face := cubeFaces[faceIndex]
	u := 2*(float64(x)+0.5)/float64(size) - 1
	v := 1 - 2*(float64(y)+0.5)/float64(size)
	return face.Axis.Add(face.Right.Scale(u)).Add(face.Up.Scale(v)).Normalize()
}

func cubeDirectionUV(direction Vec3) (int, float64, float64) {
	faceIndex := selectCubeFace(direction)
	face := cubeFaces[faceIndex]
	projection := direction.Dot(face.Axis)
	u := direction.Dot(face.Right) / projection
	v := direction.Dot(face.Up) / projection
	return faceIndex, u, v
}

func selectCubeFace(direction Vec3) int {
	axes := []float64{math.Abs(direction.X), math.Abs(direction.Y), math.Abs(direction.Z)}
	best := 0
	if axes[1] > axes[best] {
		best = 1
	}
	if axes[2] > axes[best] {
		best = 2
	}
	if direction.Axis(best) < 0 {
		return best*2 + 1
	}
	return best * 2
}

func (v Vec3) Axis(index int) float64 {
	switch index {
	case 1:
		return v.Y
	case 2:
		return v.Z
	default:
		return v.X
	}
}

func uvToPixel(u, v float64, size int) (int, int) {
	x := int(math.Floor((u + 1) * float64(size) / 2))
	y := int(math.Floor((1 - v) * float64(size) / 2))
	return clampInt(x, 0, size-1), clampInt(y, 0, size-1)
}

func cubeSample(cube CubeMap, direction Vec3) (float64, int, bool) {
	faceIndex, u, v := cubeDirectionUV(direction)
	x, y := uvToPixel(u, v, cube.Size)
	depth := cube.Faces[faceIndex][y*cube.Size+x]
	return depth, faceIndex, math.IsInf(depth, 1)
}

func (cube CubeMap) filteredVisibility(direction Vec3, receiverDistance float64) float64 {
	baseFace, u, v := cubeDirectionUV(direction)
	face := cubeFaces[baseFace]
	bias := 0.035 + receiverDistance*0.002
	blocked := 0
	samples := 0
	tapRadius := 2
	step := 1 / float64(cube.Size)

	for oy := -tapRadius; oy <= tapRadius; oy += 1 {
		for ox := -tapRadius; ox <= tapRadius; ox += 1 {
			sampleDirection := face.Axis.
				Add(face.Right.Scale(u + float64(ox)*step)).
				Add(face.Up.Scale(v + float64(oy)*step)).
				Normalize()
			depth, _, _ := cubeSample(cube, sampleDirection)
			if !math.IsInf(depth, 1) && depth <= receiverDistance-bias {
				blocked += 1
			}
			samples += 1
		}
	}
	return 1 - float64(blocked)/float64(samples)
}

func (cube CubeMap) seamStress(faceIndex, x, y int) float64 {
	baseDepth := cube.Faces[faceIndex][y*cube.Size+x]
	u := 2*(float64(x)+0.5)/float64(cube.Size) - 1
	v := 1 - 2*(float64(y)+0.5)/float64(cube.Size)
	step := 1 / float64(cube.Size)
	face := cubeFaces[faceIndex]
	routed := 0
	difference := 0.0
	samples := 0

	for oy := -2; oy <= 2; oy += 1 {
		for ox := -2; ox <= 2; ox += 1 {
			if ox == 0 && oy == 0 {
				continue
			}
			direction := face.Axis.
				Add(face.Right.Scale(u + float64(ox)*step)).
				Add(face.Up.Scale(v + float64(oy)*step)).
				Normalize()
			neighborFace, _, _ := cubeDirectionUV(direction)
			depth, _, _ := cubeSample(cube, direction)
			if neighborFace != faceIndex {
				routed += 1
			}
			if !math.IsInf(baseDepth, 1) && !math.IsInf(depth, 1) {
				difference += math.Abs(depth-baseDepth) / math.Max(baseDepth, 1)
			} else if math.IsInf(depth, 1) != math.IsInf(baseDepth, 1) {
				difference += 1
			}
			samples += 1
		}
	}
	return clampFloat(float64(routed)/float64(samples)*0.75+difference/float64(samples)*1.5, 0, 1)
}
