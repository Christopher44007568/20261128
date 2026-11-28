package main

// Variants produced by one deterministic scenario run.
type VariantFrames struct {
	Normal        *Framebuffer
	Leak          *Framebuffer
	Fixed         *Framebuffer
	ScissorCF     *Framebuffer
	BlendCF       *Framebuffer
	RepairTouched int
}

// RunScenario builds the five deterministic framebuffers and audit snapshots.
func RunScenario() (*VariantFrames, [][]StateSnapshot, error) {
	normal, normalSnaps := renderVariant(false, nil)
	leak, leakSnaps := renderVariant(true, nil)

	// Counterfactual A: repair only the scissor state item.
	scissorEntry := leakPassEntry()
	scissorEntry.ScissorEnabled = false
	scissorCF, scissorSnaps := renderVariant(true, &scissorEntry)

	// Counterfactual B: repair only the blend state item, leaving scissor dirty.
	blendEntry := leakPassEntry()
	blendEntry.Blend = BlendNone
	blendCF, blendSnaps := renderVariant(true, &blendEntry)

	fixed, fixedSnaps, repairTouched := repairLeakVariant()

	frames := &VariantFrames{
		Normal:        normal,
		Leak:          leak,
		Fixed:         fixed,
		ScissorCF:     scissorCF,
		BlendCF:       blendCF,
		RepairTouched: repairTouched,
	}
	snapshots := [][]StateSnapshot{normalSnaps, leakSnaps, scissorSnaps, blendSnaps, fixedSnaps}
	return frames, snapshots, nil
}

// renderVariant runs both passes. An optional passTwoOverride replaces the
// recorded entry state of pass two, which is how counterfactuals are built.
func renderVariant(leakEntry bool, passTwoOverride *RenderState) (*Framebuffer, []StateSnapshot) {
	frame := NewFramebuffer(frameWidth, frameHeight)
	renderer := NewRenderer(frame, RenderState{})
	renderer.Clear(colorBlack, 0)

	expectedOne := RenderState{}
	entryOne := renderer.Snapshot(1, "pass1.entry", expectedOne, nil, false)
	renderer.Run(passOneCommands())
	endOne := renderer.Snapshot(1, "pass1.end", expectedOne, nil, true)

	commands := passTwoCommands(leakEntry)
	if passTwoOverride != nil {
		commands = withEntryState(commands, *passTwoOverride)
	}
	expectedTwo := passTwoExpectedEntry()
	preRestore := renderer.Snapshot(2, "pass2.pre-restore.leak", expectedTwo, DiffState(expectedTwo, renderer.State()), false)
	renderer.Run([]DrawCommand{commands[0]})
	entryTwo := renderer.Snapshot(2, "pass2.entry", expectedTwo, DiffState(expectedTwo, renderer.State()), false)
	renderer.Run(commands[1:])
	endTwo := renderer.Snapshot(2, "pass2.end", expectedTwo, nil, true)

	return frame, []StateSnapshot{entryOne, endOne, preRestore, entryTwo, endTwo}
}

func withEntryState(commands []DrawCommand, entry RenderState) []DrawCommand {
	replaced := make([]DrawCommand, len(commands))
	copy(replaced, commands)
	replaced[0] = DrawCommand{Kind: StateSet, State: entry}
	return replaced
}

func leakPassEntry() RenderState {
	entry := passTwoExpectedEntry()
	entry.ScissorEnabled = dirtyPassOneState.ScissorEnabled
	entry.Scissor = dirtyPassOneState.Scissor
	entry.Blend = dirtyPassOneState.Blend
	return entry
}

// repairLeakVariant rebuilds the leak, then restores only the damaged
// rectangle from the pass-two entry checkpoint and replays pass two there.
// The rest of the frame is never redrawn.
func repairLeakVariant() (*Framebuffer, []StateSnapshot, int) {
	frame := NewFramebuffer(frameWidth, frameHeight)
	renderer := NewRenderer(frame, RenderState{})
	renderer.Clear(colorBlack, 0)

	expectedOne := RenderState{}
	entryOne := renderer.Snapshot(1, "pass1.entry.repair", expectedOne, nil, false)
	renderer.Run(passOneCommands())
	endOne := renderer.Snapshot(1, "pass1.end.repair", expectedOne, nil, true)

	checkpoint := frame.clone()
	leakCommands := passTwoCommands(true)
	expectedTwo := passTwoExpectedEntry()
	preRestore := renderer.Snapshot(2, "pass2.pre-restore.repair", expectedTwo, DiffState(expectedTwo, renderer.State()), false)
	renderer.Run(leakCommands[1:])

	damage := passTwoDamageRect()
	restoreDamage(frame, checkpoint, damage)

	repairRenderer := NewRenderer(frame, dirtyPassOneState)
	repairRenderer.repairClip = &damage
	repairCommands := passTwoCommands(false)
	repairRenderer.Run([]DrawCommand{repairCommands[0]})
	entryTwo := repairRenderer.Snapshot(2, "pass2.entry.repaired", expectedTwo, DiffState(expectedTwo, repairRenderer.State()), false)
	repairRenderer.Run(repairCommands[1:])

	endTwo := repairRenderer.Snapshot(2, "pass2.end.repaired", expectedTwo, nil, true)
	return frame, []StateSnapshot{entryOne, endOne, preRestore, entryTwo, endTwo}, repairRenderer.touched
}

func restoreDamage(target, checkpoint *Framebuffer, rect Rect) {
	for y := rect.Y0; y <= rect.Y1; y++ {
		for x := rect.X0; x <= rect.X1; x++ {
			idx := target.index(x, y)
			target.Color[idx] = checkpoint.Color[idx]
			target.Stencil[idx] = checkpoint.Stencil[idx]
		}
	}
}
