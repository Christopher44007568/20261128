package app

import "testing"

func TestFrameSequenceIsConservativeAndExpiresHistory(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Width, cfg.Height = 480, 270
	cfg.Frames = 4
	cfg.Save = false
	result, err := Run(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Frames) != cfg.Frames {
		t.Fatalf("frame stats = %d, want %d", len(result.Frames), cfg.Frames)
	}
	final := result.Final.Stats
	if final.Candidates < 2000 {
		t.Fatalf("expected a dense candidate set, got %d", final.Candidates)
	}
	if final.BatchTested != final.Candidates {
		t.Fatalf("maximum-age frame should re-test every candidate: tested %d of %d",
			final.BatchTested, final.Candidates)
	}
	if final.Culled == 0 || final.Passed == 0 {
		t.Fatalf("expected both culled and passed objects, got culled=%d passed=%d",
			final.Culled, final.Passed)
	}
	if final.FalseCulled != 0 {
		t.Fatalf("conservative test produced %d false culls (%d pixels)",
			final.FalseCulled, final.FalseCulledPixels)
	}
	if final.HistoryProtected < 1 || final.NewlyAppeared < 1 {
		t.Fatalf("new objects were not protected from history: protected=%d born=%d",
			final.HistoryProtected, final.NewlyAppeared)
	}
	if result.Frames[1].HistoryReused == 0 {
		t.Fatal("expected stable objects to reuse recent history before expiry")
	}
	if result.Frames[2].HistoryReused == 0 {
		t.Fatal("expected history reuse through the configured maximum age")
	}
	if result.Frames[3].HistoryReused != 0 {
		t.Fatal("history was refreshed without a real test and became permanent")
	}
	if final.Batch.TileSamples >= final.Batch.PixelChecks {
		t.Fatalf("batch did not reduce depth reads: tiles=%d pixels=%d",
			final.Batch.TileSamples, final.Batch.PixelChecks)
	}
}
