package scene

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
)

type renderStyle struct {
	base   Vec3
	hazard bool
}

func Render(loaded *LoadedScene) (*image.RGBA, error) {
	return RenderAt(loaded, 0, 0)
}

func RenderAt(loaded *LoadedScene, width, height int) (*image.RGBA, error) {
	if width == 0 {
		width = loaded.Manifest.Width
	}
	if height == 0 {
		height = loaded.Manifest.Height
	}
	if width < 64 || height < 64 {
		return nil, fmt.Errorf("render size %dx%d is too small", width, height)
	}
	camera, err := newViewCamera(loaded.Camera, width, height)
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	paintBackground(dst)
	drawGroundGrid(dst, camera)

	depth := make([]float64, width*height)
	for i := range depth {
		depth[i] = math.Inf(1)
	}

	var placeholderEdges []edge3
	for i := range loaded.Objects {
		object := &loaded.Objects[i]
		model := object.Model
		if object.ModelFailure != nil {
			model = placeholderModel()
		}
		style := styleFor(object)
		worldTriangles := worldModel(model, object.Spec)
		for _, triangle := range worldTriangles {
			rasterizeTriangle(dst, depth, camera, triangle, style)
		}
		if object.ModelFailure != nil {
			for _, triangle := range worldTriangles {
				placeholderEdges = append(placeholderEdges,
					edge3{triangle[0], triangle[1]},
					edge3{triangle[1], triangle[2]},
					edge3{triangle[2], triangle[0]},
				)
			}
		}
	}

	edges := make([]screenEdge, 0, len(placeholderEdges))
	for _, edge := range placeholderEdges {
		a, b := camera.project(edge.a), camera.project(edge.b)
		if a.Visible && b.Visible {
			edges = append(edges, screenEdge{a: a, b: b})
		}
	}
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].a.Depth+edges[i].b.Depth > edges[j].a.Depth+edges[j].b.Depth
	})
	for _, edge := range edges {
		drawLine(dst, edge.a, edge.b, color.RGBA{255, 174, 70, 255})
	}

	drawOverlays(dst, loaded, camera)
	return dst, nil
}

func paintBackground(dst *image.RGBA) {
	width, height := dst.Bounds().Dx(), dst.Bounds().Dy()
	top := [3]float64{12, 21, 37}
	bottom := [3]float64{38, 55, 79}
	for y := 0; y < height; y++ {
		t := float64(y) / float64(maxInt(1, height-1))
		band := color.RGBA{
			R: uint8(top[0] + (bottom[0]-top[0])*t),
			G: uint8(top[1] + (bottom[1]-top[1])*t),
			B: uint8(top[2] + (bottom[2]-top[2])*t),
			A: 255,
		}
		fillRect(dst, 0, y, width, 1, band)
	}
}

func drawGroundGrid(dst *image.RGBA, camera viewCamera) {
	gridInk := color.RGBA{66, 91, 119, 255}
	for i := -8; i <= 8; i++ {
		value := float64(i)
		drawWorldLine(dst, camera, Vec3{value, -0.01, -8}, Vec3{value, -0.01, 8}, gridInk)
		drawWorldLine(dst, camera, Vec3{-8, -0.01, value}, Vec3{8, -0.01, value}, gridInk)
	}
}

func drawWorldLine(dst *image.RGBA, camera viewCamera, a, b Vec3, ink color.RGBA) {
	pa, pb := camera.project(a), camera.project(b)
	if pa.Visible && pb.Visible {
		drawLine(dst, pa, pb, ink)
	}
}

func drawLine(dst *image.RGBA, a, b projected, ink color.RGBA) {
	dx := int(math.Round(b.X - a.X))
	dy := int(math.Round(b.Y - a.Y))
	steps := maxInt(absInt(dx), absInt(dy))
	if steps == 0 {
		fillRect(dst, int(a.X), int(a.Y), 1, 1, ink)
		return
	}
	for step := 0; step <= steps; step++ {
		t := float64(step) / float64(steps)
		x := int(math.Round(a.X + (b.X-a.X)*t))
		y := int(math.Round(a.Y + (b.Y-a.Y)*t))
		fillRect(dst, x, y, 1, 1, ink)
	}
}

func styleFor(object *LoadedObject) renderStyle {
	if object.ModelFailure != nil {
		return renderStyle{base: Vec3{1.0, 0.52, 0.08}, hazard: true}
	}
	if object.MaterialFailure != nil {
		return renderStyle{base: Vec3{0.92, 0.08, 0.45}, hazard: true}
	}
	if object.Material == nil {
		return renderStyle{base: Vec3{0.92, 0.08, 0.45}, hazard: true}
	}
	return renderStyle{
		base:   vec3(object.Material.BaseColor),
		hazard: object.Material.Checker,
	}
}

func placeholderModel() *Model {
	vertices := [][3]float64{
		{-0.65, 0, -0.65}, {0.65, 0, -0.65}, {0.65, 1.3, -0.65}, {-0.65, 1.3, -0.65},
		{-0.65, 0, 0.65}, {0.65, 0, 0.65}, {0.65, 1.3, 0.65}, {-0.65, 1.3, 0.65},
	}
	triangles := []Triangle{
		{Vertices: [3]int{0, 1, 2}}, {Vertices: [3]int{0, 2, 3}},
		{Vertices: [3]int{5, 4, 7}}, {Vertices: [3]int{5, 7, 6}},
		{Vertices: [3]int{4, 0, 3}}, {Vertices: [3]int{4, 3, 7}},
		{Vertices: [3]int{1, 5, 6}}, {Vertices: [3]int{1, 6, 2}},
		{Vertices: [3]int{3, 2, 6}}, {Vertices: [3]int{3, 6, 7}},
		{Vertices: [3]int{4, 5, 1}}, {Vertices: [3]int{4, 1, 0}},
	}
	return &Model{Name: "placeholder", Vertices: vertices, Triangles: triangles}
}

type worldTriangle [3]Vec3

func worldModel(model *Model, object Object) []worldTriangle {
	triangles := make([]worldTriangle, 0, len(model.Triangles))
	for _, triangle := range model.Triangles {
		var converted worldTriangle
		for i, index := range triangle.Vertices {
			converted[i] = transformPoint(vec3(model.Vertices[index]), object)
		}
		triangles = append(triangles, converted)
	}
	return triangles
}

func rasterizeTriangle(dst *image.RGBA, depth []float64, camera viewCamera, triangle worldTriangle, style renderStyle) {
	var points [3]projected
	for i, vertex := range triangle {
		points[i] = camera.project(vertex)
		if !points[i].Visible {
			return
		}
	}
	minX := maxInt(0, int(math.Floor(math.Min(points[0].X, math.Min(points[1].X, points[2].X)))))
	maxX := minInt(dst.Bounds().Dx()-1, int(math.Ceil(math.Max(points[0].X, math.Max(points[1].X, points[2].X)))))
	minY := maxInt(0, int(math.Floor(math.Min(points[0].Y, math.Min(points[1].Y, points[2].Y)))))
	maxY := minInt(dst.Bounds().Dy()-1, int(math.Ceil(math.Max(points[0].Y, math.Max(points[1].Y, points[2].Y)))))
	if minX > maxX || minY > maxY {
		return
	}
	area := edgeFunction(points[0], points[1], float64(points[2].X), float64(points[2].Y))
	if math.Abs(area) < 1e-9 {
		return
	}
	normal := triangle[1].Sub(triangle[0]).Cross(triangle[2].Sub(triangle[0])).Normalize()
	center := triangle[0].Add(triangle[1]).Add(triangle[2]).Mul(1.0 / 3.0)
	if normal.Dot(camera.position.Sub(center)) < 0 {
		normal = normal.Mul(-1)
	}
	light := Vec3{-0.4, 0.85, 0.32}.Normalize()
	diffuse := math.Max(0, normal.Dot(light))
	halfVector := light.Sub(camera.position.Sub(center).Normalize()).Normalize()
	specular := math.Pow(math.Max(0, normal.Dot(halfVector)), 28) * 0.35

	width := dst.Bounds().Dx()
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edgeFunction(points[1], points[2], px, py) / area
			w1 := edgeFunction(points[2], points[0], px, py) / area
			w2 := 1 - w0 - w1
			if w0 < -1e-6 || w1 < -1e-6 || w2 < -1e-6 {
				continue
			}
			z := w0*points[0].Depth + w1*points[1].Depth + w2*points[2].Depth
			offset := y*width + x
			if z >= depth[offset] {
				continue
			}
			depth[offset] = z
			world := triangle[0].Mul(w0).Add(triangle[1].Mul(w1)).Add(triangle[2].Mul(w2))
			base := style.base
			if style.hazard && (checkerCell(world)+checkerCell(world.Add(Vec3{0.4, 0, 0})))%2 == 0 {
				base = base.Mul(0.24)
			}
			intensity := 0.28 + 0.72*diffuse
			ink := color.RGBA{
				R: clampByte(base.X*intensity + specular),
				G: clampByte(base.Y*intensity + specular),
				B: clampByte(base.Z*intensity + specular),
				A: 255,
			}
			dst.SetRGBA(x, y, ink)
		}
	}
}

func checkerCell(world Vec3) int {
	x := int(math.Floor(world.X * 3))
	y := int(math.Floor((world.Y + world.Z*0.35) * 3))
	return absInt(x) + absInt(y)
}

func edgeFunction(a, b projected, px, py float64) float64 {
	return (px-a.X)*(b.Y-a.Y) - (py-a.Y)*(b.X-a.X)
}

func clampByte(value float64) uint8 {
	if value <= 0 {
		return 0
	}
	if value >= 1 {
		return 255
	}
	return uint8(math.Round(value * 255))
}

type edge3 struct {
	a, b Vec3
}

type screenEdge struct {
	a, b projected
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
