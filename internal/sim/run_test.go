package sim

import "testing"

func TestRunConservativeEliminatesFalseCulls(t *testing.T) {
	p := DefaultParams()
	res := Run(BuildScene(), p)

	if len(res.Frames) != p.Frames {
		t.Fatalf("got %d frames, want %d", len(res.Frames), p.Frames)
	}
	naiveEvents, consEvents := 0, 0
	for _, f := range res.Frames {
		naiveEvents += f.Naive.FalseCulled
		consEvents += f.Conservative.FalseCulled
		if f.GroundVisible < 0 || f.GroundVisible > f.Candidates {
			t.Fatalf("frame %d has impossible visible count", f.Frame)
		}
		// A conservative culler may keep extra boundary boxes, but it must
		// never drop a truly visible one.
		if f.Conservative.Kept < f.GroundVisible {
			t.Fatalf("frame %d: conservative kept %d < ground truth %d",
				f.Frame, f.Conservative.Kept, f.GroundVisible)
		}
		if f.Conservative.HoleCoverage != 0 {
			t.Fatalf("frame %d has conservative hole coverage %f", f.Frame, f.Conservative.HoleCoverage)
		}
	}
	if naiveEvents == 0 {
		t.Fatal("scenario must produce naive false culls")
	}
	if consEvents != 0 {
		t.Fatalf("conservative culler must not false-cull, got %d", consEvents)
	}
}

func TestRunCellMatrixConsistency(t *testing.T) {
	p := DefaultParams()
	res := Run(BuildScene(), p)
	bang, hash := 0, 0
	for frame := 0; frame < p.Frames; frame++ {
		for id := range res.Objects {
			switch res.Cell[frame][id] {
			case '!':
				bang++
			case '#':
				hash++
			case '.':
			default:
				t.Fatalf("unexpected cell rune %q", res.Cell[frame][id])
			}
		}
	}
	if bang == 0 || hash == 0 {
		t.Fatalf("matrix must contain both kept (#=%d) and false-culled (!=%d) cells", hash, bang)
	}
}
