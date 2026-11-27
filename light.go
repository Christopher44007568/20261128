package main

const (
	shadowBiasConst = 0.004
	shadowBiasSlope = 0.025
)

// Light is a point light whose shadow map lives in one atlas slot.
type Light struct {
	ID      int
	Pos     Vec3
	Color   Vec3
	MapSize int
	MVP     Mat4 // world -> light clip space (orthographic)
}

func NewLight(id int, pos, color Vec3, mapSize int) Light {
	view := LookAt(pos, Vec3{0, 1, 0}, Vec3{0, 0, -1})
	proj := Ortho(-22, 22, -22, 22, 1, 70)
	return Light{
		ID: id, Pos: pos, Color: color, MapSize: mapSize,
		MVP: Mat4Mul(proj, view),
	}
}

// RenderShadow draws the scene depth into this light's atlas slot.
// Fallback lights have no slot and render nothing.
func (l Light) RenderShadow(a *Atlas, tris []Triangle) {
	slot, ok := a.SlotOf(l.ID)
	if !ok || slot.Fallback {
		return
	}
	a.RasterizeDepth(slot, tris, l.MVP)
}

// ShadowAt returns 1 when world is lit by this light, 0 when shadowed.
// Fallback lights always return 1 (the overflow fallback: no shadow).
// The depth bias is slope-scaled against the surface normal to avoid acne.
func (l Light) ShadowAt(a *Atlas, world, normal Vec3) float32 {
	slot, ok := a.SlotOf(l.ID)
	if !ok || slot.Fallback {
		return 1
	}
	cos := normal.Dot(l.Pos.Sub(world).Norm())
	if cos < 0 {
		cos = -cos
	}
	bias := shadowBiasConst + shadowBiasSlope*(1-cos)
	c, w := l.MVP.MulVec(world)
	if w <= 0 {
		return 1
	}
	nx, ny, nz := c.X/w, c.Y/w, c.Z/w
	if nx < -1 || nx > 1 || ny < -1 || ny > 1 || nz < 0 || nz > 1 {
		return 1
	}
	u := (nx*0.5 + 0.5) * float32(slot.W)
	v := (1 - (ny*0.5 + 0.5)) * float32(slot.H)
	// 4-tap PCF over the slot's texels.
	var lit float32
	for _, o := range [4][2]float32{{-0.5, -0.5}, {0.5, -0.5}, {-0.5, 0.5}, {0.5, 0.5}} {
		tx := slot.X + clampi(int(u+o[0]), 0, slot.W-1)
		ty := slot.Y + clampi(int(v+o[1]), 0, slot.H-1)
		if nz-bias <= a.Depth[ty*a.W+tx] {
			lit += 0.25
		}
	}
	return lit
}

// BuildLights returns the six demo lights.
func BuildLights() []Light {
	return []Light{
		NewLight(1, Vec3{14, 18, 10}, Vec3{1.0, 0.95, 0.85}, 256),
		NewLight(2, Vec3{-14, 16, 8}, Vec3{0.55, 0.7, 1.0}, 256),
		NewLight(3, Vec3{8, 14, -14}, Vec3{1.0, 0.6, 0.45}, 256),
		NewLight(4, Vec3{-9, 12, -12}, Vec3{0.5, 1.0, 0.55}, 256),
		NewLight(5, Vec3{0, 20, 14}, Vec3{0.9, 0.85, 1.0}, 256),
		NewLight(6, Vec3{-16, 10, 2}, Vec3{1.0, 0.85, 0.6}, 256),
	}
}
