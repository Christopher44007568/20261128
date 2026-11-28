package main

// Renderer replays recorded draw commands against a mutable RenderState.
type Renderer struct {
	frame      *Framebuffer
	state      RenderState
	repairClip *Rect
	touched    int
}

func NewRenderer(frame *Framebuffer, initial RenderState) *Renderer {
	return &Renderer{frame: frame, state: initial}
}

func (r *Renderer) State() RenderState { return r.state }

// Clear resets every pixel of the target, independent of scissor state.
func (r *Renderer) Clear(color RGB, stencilValue uint8) {
	for i := range r.frame.Color {
		r.frame.Color[i] = color
		r.frame.Stencil[i] = stencilValue
		r.touched++
	}
}

// Run replays one full command list and returns the end-of-pass state.
func (r *Renderer) Run(commands []DrawCommand) RenderState {
	for _, cmd := range commands {
		r.runCommand(cmd)
	}
	return r.state
}

func (r *Renderer) runCommand(cmd DrawCommand) {
	switch cmd.Kind {
	case DrawRect:
		r.rasterRect(cmd)
	case DrawDisk:
		r.rasterDisk(cmd)
	case StencilMark:
		r.rasterStencilMark(cmd)
	case StateSet:
		r.state = cmd.State
	case DisableStencil:
		r.state.Stencil = StencilState{Enabled: false}
	}
}

func (r *Renderer) passStencilAt(x, y int) bool {
	if !r.state.Stencil.Enabled {
		return true
	}
	current := r.frame.Stencil[r.frame.index(x, y)]
	if r.state.Stencil.Func == StencilEqual && current != r.state.Stencil.Ref {
		return false
	}
	return true
}

func (r *Renderer) insideScissor(x, y int) bool {
	if r.repairClip != nil && !r.repairClip.contains(x, y) {
		return false
	}
	if !r.state.ScissorEnabled {
		return true
	}
	return r.state.Scissor.contains(x, y)
}

func (r *Renderer) rasterRect(cmd DrawCommand) {
	for y := cmd.Rect.Y0; y <= cmd.Rect.Y1; y++ {
		for x := cmd.Rect.X0; x <= cmd.Rect.X1; x++ {
			r.writePixel(x, y, cmd)
		}
	}
}

func (r *Renderer) rasterDisk(cmd DrawCommand) {
	rr := float64(cmd.Radius * cmd.Radius)
	for y := cmd.Cy - cmd.Radius; y <= cmd.Cy+cmd.Radius; y++ {
		for x := cmd.Cx - cmd.Radius; x <= cmd.Cx+cmd.Radius; x++ {
			dx := float64(x - cmd.Cx)
			dy := float64(y - cmd.Cy)
			if dx*dx+dy*dy <= rr {
				r.writePixel(x, y, cmd)
			}
		}
	}
}

func (r *Renderer) rasterStencilMark(cmd DrawCommand) {
	if !r.state.Stencil.Enabled || r.state.Stencil.Op != StencilReplace {
		return
	}
	for y := cmd.Rect.Y0; y <= cmd.Rect.Y1; y++ {
		for x := cmd.Rect.X0; x <= cmd.Rect.X1; x++ {
			if r.insideScissor(x, y) {
				r.frame.Stencil[r.frame.index(x, y)] = r.state.Stencil.Ref
				r.touched++
			}
		}
	}
}

func (r *Renderer) writePixel(x, y int, cmd DrawCommand) {
	if x < 0 || y < 0 || x >= r.frame.Width || y >= r.frame.Height {
		return
	}
	if !r.insideScissor(x, y) || !r.passStencilAt(x, y) {
		return
	}
	idx := r.frame.index(x, y)
	r.frame.Color[idx] = r.applyBlend(r.frame.Color[idx], cmd.Color, cmd.Alpha)
	r.touched++
}

func (r *Renderer) applyBlend(dst, src RGB, alpha float64) RGB {
	switch r.state.Blend {
	case BlendAlpha:
		return RGB{
			R: src.R*alpha + dst.R*(1-alpha),
			G: src.G*alpha + dst.G*(1-alpha),
			B: src.B*alpha + dst.B*(1-alpha),
		}
	case BlendAdd:
		return clampRGB(RGB{
			R: dst.R + src.R*alpha,
			G: dst.G + src.G*alpha,
			B: dst.B + src.B*alpha,
		})
	default:
		return src
	}
}

func clampRGB(c RGB) RGB {
	return RGB{clamp01(c.R), clamp01(c.G), clamp01(c.B)}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
