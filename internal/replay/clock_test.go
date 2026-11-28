package replay

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestClockAdvancePauseAndSpeed(t *testing.T) {
	clock := NewClock()

	if got := clock.Advance(100 * time.Millisecond); got != 100*time.Millisecond {
		t.Fatalf("first advance = %s, want 100ms", got)
	}
	if err := clock.SetSpeed(2); err != nil {
		t.Fatalf("SetSpeed(2): %v", err)
	}
	if got := clock.Advance(100 * time.Millisecond); got != 200*time.Millisecond {
		t.Fatalf("2x advance = %s, want 200ms", got)
	}
	if got := clock.Now(); got != 300*time.Millisecond {
		t.Fatalf("clock now = %s, want 300ms", got)
	}

	clock.Pause()
	if got := clock.Advance(100 * time.Millisecond); got != 0 {
		t.Fatalf("paused advance = %s, want 0", got)
	}
	if got := clock.Now(); got != 300*time.Millisecond {
		t.Fatalf("paused clock now = %s, want 300ms", got)
	}

	if err := clock.SetSpeed(0.5); err != nil {
		t.Fatalf("SetSpeed(0.5): %v", err)
	}
	clock.Resume()
	if got := clock.Advance(100 * time.Millisecond); got != 50*time.Millisecond {
		t.Fatalf("0.5x advance = %s, want 50ms", got)
	}
	if got := clock.Now(); got != 350*time.Millisecond {
		t.Fatalf("clock now = %s, want 350ms", got)
	}
}

func TestClockRejectsInvalidSpeedWithoutMutation(t *testing.T) {
	tests := []float64{0, -1, 0.001, 17, math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, speed := range tests {
		t.Run("speed", func(t *testing.T) {
			clock := NewClock()
			err := clock.SetSpeed(speed)
			if !errors.Is(err, ErrInvalidSpeed) {
				t.Fatalf("SetSpeed(%v) error = %v, want ErrInvalidSpeed", speed, err)
			}
			if clock.Speed() != 1 {
				t.Fatalf("speed mutated to %v after rejection", clock.Speed())
			}
		})
	}
}

func TestClockStateTransitionsAreIdempotent(t *testing.T) {
	clock := NewClock()
	if !clock.Pause() {
		t.Fatal("first Pause should change state")
	}
	if clock.Pause() {
		t.Fatal("second Pause should be a no-op")
	}
	if !clock.Resume() {
		t.Fatal("first Resume should change state")
	}
	if clock.Resume() {
		t.Fatal("second Resume should be a no-op")
	}
}
