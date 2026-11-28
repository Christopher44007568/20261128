package scene

import (
	"math"

	"occlusiondemo/internal/geom"
	"occlusiondemo/internal/render"
)

type EnvObject struct {
	Name  string
	Box   geom.Box
	Color render.Color
}

type Instance struct {
	ID        int
	BornFrame int
	Box       geom.Box
	Color     render.Color
}

type Scene struct {
	Frame     int
	Camera    render.Camera
	Env       []EnvObject
	Instances []Instance
}

func Build(frame, width, height int) Scene {
	s := Scene{
		Frame:  frame,
		Camera: render.NewCamera(geom.Vec3{X: 0, Y: 4.4, Z: -16}, geom.Vec3{X: 0, Y: 3.1, Z: 20}, geom.Vec3{Y: 1}, 55, width, height),
	}
	s.Env = environment()
	s.Instances = append(s.Instances, instanceGrid(1000, 44, 25, 39, -14.5, 14.5, 0.3, 8.4, 0.27, 0.42, 0.23, 0)...)
	s.Instances = append(s.Instances, instanceGrid(4000, 36, 20, 31, -11.0, 11.0, 0.3, 7.6, 0.32, 0.52, 0.28, 1)...)
	s.Instances = append(s.Instances, instanceGrid(8000, 24, 14, 23.2, -7.6, 7.6, 0.4, 6.6, 0.38, 0.65, 0.33, 2)...)
	s.Instances = append(s.Instances, movers(frame)...)
	s.Instances = append(s.Instances, newlyAppeared(frame)...)
	return s
}

func environment() []EnvObject {
	env := []EnvObject{
		{Name: "floor", Box: geom.NewBox(-28, -0.8, -14, 28, 0, 58), Color: render.Color{R: 61, G: 67, B: 70}},
		{Name: "back wall", Box: geom.NewBox(-22, 0, 52, 22, 16, 53), Color: render.Color{R: 72, G: 86, B: 92}},
		{Name: "left mass", Box: geom.NewBox(-18, 0, 13, -4.0, 11, 14.2), Color: render.Color{R: 139, G: 124, B: 100}},
		{Name: "right mass", Box: geom.NewBox(4.0, 0, 18, 18, 11, 19.2), Color: render.Color{R: 124, G: 127, B: 113}},
		{Name: "upper center wall", Box: geom.NewBox(-5.2, 5.5, 25, 5.2, 12, 26), Color: render.Color{R: 103, G: 96, B: 90}},
		{Name: "lower center wall", Box: geom.NewBox(-5.2, 0, 25, 5.2, 1.7, 26), Color: render.Color{R: 91, G: 100, B: 103}},
		{Name: "portal A left", Box: geom.NewBox(-5.1, 0, 8, -4.55, 8.2, 8.65), Color: render.Color{R: 173, G: 137, B: 65}},
		{Name: "portal A right", Box: geom.NewBox(4.55, 0, 8, 5.1, 8.2, 8.65), Color: render.Color{R: 173, G: 137, B: 65}},
		{Name: "portal A top", Box: geom.NewBox(-5.1, 7.7, 8, 5.1, 8.2, 8.65), Color: render.Color{R: 184, G: 148, B: 75}},
		{Name: "portal B left", Box: geom.NewBox(-3.0, 0, 19.5, -2.52, 6.8, 20.1), Color: render.Color{R: 145, G: 124, B: 83}},
		{Name: "portal B right", Box: geom.NewBox(2.52, 0, 19.5, 3.0, 6.8, 20.1), Color: render.Color{R: 145, G: 124, B: 83}},
		{Name: "portal B top", Box: geom.NewBox(-3.0, 6.3, 19.5, 3.0, 6.8, 20.1), Color: render.Color{R: 158, G: 134, B: 91}},
		{Name: "side beam left", Box: geom.NewBox(-18, 8.0, 14, -4.0, 8.5, 34), Color: render.Color{R: 160, G: 143, B: 109}},
		{Name: "side beam right", Box: geom.NewBox(4.0, 9.4, 19, 18, 9.9, 38), Color: render.Color{R: 146, G: 146, B: 120}},
		{Name: "rear frame left", Box: geom.NewBox(-6.4, 0, 31, -6.0, 9.0, 31.4), Color: render.Color{R: 132, G: 120, B: 91}},
		{Name: "rear frame right", Box: geom.NewBox(6.0, 0, 31, 6.4, 9.0, 31.4), Color: render.Color{R: 132, G: 120, B: 91}},
		{Name: "rear frame top", Box: geom.NewBox(-6.4, 8.5, 31, 6.4, 9.0, 31.4), Color: render.Color{R: 142, G: 129, B: 96}},
		{Name: "thin pole 1", Box: geom.NewBox(-1.23, 0, 11.4, -1.17, 8.1, 11.47), Color: render.Color{R: 212, G: 203, B: 158}},
		{Name: "thin pole 2", Box: geom.NewBox(0.36, 0, 11.4, 0.42, 8.1, 11.47), Color: render.Color{R: 212, G: 203, B: 158}},
		{Name: "thin pole 3", Box: geom.NewBox(1.83, 0, 11.4, 1.89, 8.1, 11.47), Color: render.Color{R: 202, G: 194, B: 151}},
		{Name: "thin cable", Box: geom.NewBox(-4.8, 6.1, 11.8, 4.8, 6.16, 11.86), Color: render.Color{R: 193, G: 184, B: 149}},
	}
	return env
}

func instanceGrid(idBase, cols, rows int, z, x0, x1, y0, y1, w, h, d float64, mode int) []Instance {
	out := make([]Instance, 0, cols*rows)
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			id := idBase + row*cols + col
			hsh := hash32(uint32(id) * 0x9e3779b9)
			jx := (float64(hsh&1023)/1023 - 0.5) * 0.22
			jy := (float64((hsh>>10)&1023)/1023 - 0.5) * 0.12
			jz := (float64((hsh>>20)&511)/511 - 0.5) * 1.4
			x := x0 + (x1-x0)*float64(col)/float64(cols-1) + jx
			y := y0 + (y1-y0)*float64(row)/float64(rows-1) + jy
			scale := 0.82 + float64(hsh&255)/255*0.45
			bw, bh, bd := w*scale, h*scale, d*scale
			if mode == 2 && (hsh&7) == 0 {
				bh *= 1.8
			}
			out = append(out, Instance{
				ID: id, BornFrame: -1,
				Box: geom.NewBox(
					x-bw/2, math.Max(0.05, y-bh/2), z+jz-bd/2,
					x+bw/2, math.Max(0.12, y+bh/2), z+jz+bd/2,
				),
				Color: colorForID(id),
			})
		}
	}
	return out
}

func movers(frame int) []Instance {
	if frame == 0 {
		return nil
	}
	out := make([]Instance, 0, 14)
	for i := 0; i < 14; i++ {
		id := 20000 + i
		x := -3.2 + float64(i)*0.48 + float64(frame)*0.04
		y := 0.55 + float64(i%4)*0.62
		z := 17.2 + float64(i%3)*0.7 - float64(frame)*0.35
		out = append(out, Instance{
			ID: id, BornFrame: 1,
			Box:   geom.NewBox(x-0.18, y-0.24, z-0.12, x+0.18, y+0.24, z+0.12),
			Color: render.Color{R: 236, G: 112, B: 76},
		})
	}
	return out
}

func newlyAppeared(frame int) []Instance {
	if frame < 1 {
		return nil
	}
	out := make([]Instance, 0, 8)
	for i := 0; i < 8; i++ {
		id := 30000 + frame*100 + i
		x := -2.1 + float64(i)*0.6
		y := 1.0 + float64((frame+i)%4)*0.72
		z := 21.0 + float64(i%2)*0.55
		out = append(out, Instance{
			ID: id, BornFrame: frame,
			Box:   geom.NewBox(x-0.2, y-0.25, z-0.15, x+0.2, y+0.25, z+0.15),
			Color: render.Color{R: 77, G: 215, B: 190},
		})
	}
	return out
}

func colorForID(id int) render.Color {
	palette := [...]render.Color{
		{R: 205, G: 88, B: 68}, {R: 222, G: 148, B: 63},
		{R: 89, G: 151, B: 168}, {R: 115, G: 157, B: 92},
		{R: 170, G: 106, B: 154}, {R: 196, G: 174, B: 91},
	}
	c := palette[(id/7)%len(palette)]
	h := hash32(uint32(id))
	shift := int(h%31) - 15
	clamp := func(v int) uint8 {
		return uint8(max(35, min(235, v+shift)))
	}
	return render.Color{R: clamp(int(c.R)), G: clamp(int(c.G)), B: clamp(int(c.B))}
}

func hash32(v uint32) uint32 {
	v ^= v >> 16
	v *= 0x7feb352d
	v ^= v >> 15
	v *= 0x846ca68b
	v ^= v >> 16
	return v
}
