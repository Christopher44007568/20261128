package main

const (
	frameWidth  = 120
	frameHeight = 90
	stencilRef  = 7
)

var (
	colorBlack = RGB{0, 0, 0}
	colorGray  = RGB{0.42, 0.42, 0.48}
	colorCyan  = RGB{0.05, 0.75, 0.9}
	colorBlue  = RGB{0.15, 0.35, 0.95}
	colorGreen = RGB{0.2, 0.85, 0.25}
	colorRed   = RGB{0.9, 0.15, 0.15}
	colorWhite = RGB{1, 1, 1}
)

// dirtyPassOneState is the state left enabled at the end of pass one.
// Pass two's contract expects a clean entry, so reusing it is the leak.
var dirtyPassOneState = RenderState{
	ScissorEnabled: true,
	Scissor:        Rect{X0: 20, Y0: 20, X1: 80, Y1: 60},
	Blend:          BlendAlpha,
	Stencil:        StencilState{Enabled: false},
}

func passTwoExpectedEntry() RenderState {
	return RenderState{
		ScissorEnabled: false,
		Blend:          BlendNone,
		Stencil: StencilState{
			Enabled: true,
			Ref:     stencilRef,
			Func:    StencilEqual,
			Op:      StencilKeep,
		},
	}
}

// passOneCommands builds the recorded command stream for the background pass.
func passOneCommands() []DrawCommand {
	stencilWrite := RenderState{
		Stencil: StencilState{Enabled: true, Ref: stencilRef, Func: StencilAlways, Op: StencilReplace},
	}
	return []DrawCommand{
		{Kind: DrawRect, Color: colorGray, Alpha: 1, Rect: Rect{8, 56, 112, 82}},
		{Kind: StateSet, State: stencilWrite},
		{Kind: StencilMark, Rect: Rect{70, 28, 100, 55}},
		{Kind: StateSet, State: dirtyPassOneState},
		{Kind: DrawRect, Color: colorCyan, Alpha: 0.35, Rect: Rect{24, 24, 76, 56}},
	}
}

// passTwoCommands builds the foreground pass. With leakEntry=false the first
// state set restores the full contracted entry state. With leakEntry=true it
// only restores stencil, preserving the scissor and blend pollution.
func passTwoCommands(leakEntry bool) []DrawCommand {
	entry := passTwoExpectedEntry()
	if leakEntry {
		entry.ScissorEnabled = dirtyPassOneState.ScissorEnabled
		entry.Scissor = dirtyPassOneState.Scissor
		entry.Blend = dirtyPassOneState.Blend
	}

	return []DrawCommand{
		{Kind: StateSet, State: entry},
		{Kind: DrawRect, Color: colorRed, Alpha: 1, Rect: Rect{84, 30, 104, 48}},
		{Kind: DisableStencil},
		{Kind: DrawDisk, Color: colorWhite, Alpha: 0.6, Cx: 40, Cy: 40, Radius: 10},
		{Kind: DrawRect, Color: colorBlue, Alpha: 1, Rect: Rect{10, 6, 100, 16}},
		{Kind: DrawDisk, Color: colorGreen, Alpha: 1, Cx: 60, Cy: 34, Radius: 14},
	}
}

// passTwoDamageRect is the bounding box of every color write in pass two.
// Targeted repair may touch only this rectangle, never the whole frame.
func passTwoDamageRect() Rect {
	return Rect{X0: 10, Y0: 6, X1: 104, Y1: 50}
}
