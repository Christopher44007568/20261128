package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	frames, snapshotSets, err := RunScenario()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	diagnosis := Diagnose(frames)

	outputs := []struct {
		path    string
		comment string
		frame   *Framebuffer
	}{
		{"artifacts/normal.ppm", "statelab normal: pass-two clean entry contract", frames.Normal},
		{"artifacts/leak.ppm", "statelab leak: scissor+blend carried over from pass one", frames.Leak},
		{"artifacts/fixed.ppm", "statelab fixed: damaged rect restored and pass two replayed", frames.Fixed},
	}
	for _, output := range outputs {
		if err := WritePPM(output.path, output.comment, output.frame); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	fmt.Print(renderReport(snapshotSets, diagnosis, outputs))
}

func renderReport(sets [][]StateSnapshot, diagnosis Diagnosis, outputs []struct {
	path    string
	comment string
	frame   *Framebuffer
}) string {
	var report strings.Builder
	report.WriteString("statelab render-pass state leak audit\n")
	report.WriteString("=====================================\n\n")

	names := []string{"normal", "leak", "counterfactual/scissor-only-fix", "counterfactual/blend-only-fix", "targeted-repair"}
	for i, snapshots := range sets {
		report.WriteString(fmt.Sprintf("[%s]\n", names[i]))
		for _, snap := range snapshots {
			report.WriteString(formatSnapshot(snap))
		}
		report.WriteByte('\n')
	}

	report.WriteString("pass-two entry contract violations\n")
	report.WriteString("----------------------------------\n")
	for _, mismatch := range diagnosis.EntryMismatches {
		report.WriteString(fmt.Sprintf("- %s: expected=%s actual=%s\n", mismatch.Path, mismatch.Expected, mismatch.Actual))
	}

	report.WriteString("\npixel attribution\n")
	report.WriteString("-----------------\n")
	report.WriteString(formatFinding("first bad pixel", diagnosis.FirstBadPixel))
	if diagnosis.BlendWitness != nil {
		report.WriteString(formatFinding("blend-only witness", *diagnosis.BlendWitness))
	}
	report.WriteString(fmt.Sprintf("leak mismatches: %d pixels\n", diagnosis.LeakMismatchCount))
	report.WriteString(fmt.Sprintf("pixels fixed by restoring only scissor: %d\n", diagnosis.ScissorFixedCount))
	report.WriteString(fmt.Sprintf("pixels fixed by restoring only blend: %d\n", diagnosis.BlendFixedCount))

	report.WriteString("\ntargeted repair evidence\n")
	report.WriteString("------------------------\n")
	report.WriteString(fmt.Sprintf("damage rect: %s\n", formatRect(diagnosis.Damage)))
	report.WriteString(fmt.Sprintf("damage area: %d pixels; repair actually wrote: %d pixels; frame: %d pixels\n",
		diagnosis.DamageArea, diagnosis.RepairTouched, frameWidth*frameHeight))
	report.WriteString(fmt.Sprintf("pixels outside damage rect unchanged: %v\n", diagnosis.OutsideUntouched))
	report.WriteString(fmt.Sprintf("fixed frame byte-identical (quantized) to normal: %v\n", diagnosis.FixedMatches))

	report.WriteString("\noutputs\n")
	report.WriteString("-------\n")
	for _, output := range outputs {
		report.WriteString(fmt.Sprintf("- %s\n", output.path))
	}
	return report.String()
}

func formatSnapshot(snap StateSnapshot) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("  %s\n", snap.Label))
	if len(snap.EntryMismatches) == 0 {
		builder.WriteString("    entry: matches contract\n")
	} else {
		for _, mismatch := range snap.EntryMismatches {
			builder.WriteString(fmt.Sprintf("    entry violation: %s actual=%s\n", mismatch.Path, mismatch.Actual))
		}
	}
	if snap.HasEndState {
		builder.WriteString(fmt.Sprintf("    end: scissor.enabled=%v blend=%s stencil.enabled=%v\n",
			snap.AtEnd.ScissorEnabled, snap.AtEnd.Blend, snap.AtEnd.Stencil.Enabled))
	} else {
		builder.WriteString("    end: pending\n")
	}
	builder.WriteString(fmt.Sprintf("    fingerprint: color=%#x stencil=%#x\n",
		snap.ColorFingerprint, snap.DepthFingerprint))
	return builder.String()
}

func formatFinding(title string, finding PixelFinding) string {
	want := fmt.Sprintf("(%.3f,%.3f,%.3f)", finding.Want.R, finding.Want.G, finding.Want.B)
	got := fmt.Sprintf("(%.3f,%.3f,%.3f)", finding.Got.R, finding.Got.G, finding.Got.B)
	return fmt.Sprintf(
		"- %s %s: want=%s got=%s\n  back-reference: %s\n  evidence: %s\n",
		title, finding.Location(), want, got,
		strings.Join(finding.StatePaths, ", "), finding.Evidence)
}
