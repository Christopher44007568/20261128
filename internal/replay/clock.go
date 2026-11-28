package replay

import (
	"errors"
	"fmt"
	"math"
	"time"
)

const (
	MinSpeed = 0.01
	MaxSpeed = 16.0
)

var ErrInvalidSpeed = errors.New("speed must be finite and between 0.01x and 16x")

// Clock is a virtual scene clock. It never reads wall-clock time.
type Clock struct {
	now    time.Duration
	paused bool
	speed  float64
}

func NewClock() *Clock {
	return &Clock{speed: 1}
}

func (c *Clock) Now() time.Duration {
	return c.now
}

func (c *Clock) Paused() bool {
	return c.paused
}

func (c *Clock) Speed() float64 {
	return c.speed
}

// Pause reports whether the clock changed state.
func (c *Clock) Pause() bool {
	if c.paused {
		return false
	}
	c.paused = true
	return true
}

// Resume reports whether the clock changed state.
func (c *Clock) Resume() bool {
	if !c.paused {
		return false
	}
	c.paused = false
	return true
}

func (c *Clock) SetSpeed(speed float64) error {
	if !validSpeed(speed) {
		return fmt.Errorf("%w: %v", ErrInvalidSpeed, speed)
	}
	c.speed = speed
	return nil
}

// Advance consumes one fixed presentation interval and returns the scene time
// that elapsed. Paused clocks still consume presentation frames, but add no
// scene time.
func (c *Clock) Advance(presentationDelta time.Duration) time.Duration {
	if c.paused || presentationDelta <= 0 {
		return 0
	}

	sceneDelta := time.Duration(math.Round(float64(presentationDelta) * c.speed))
	c.now += sceneDelta
	return sceneDelta
}

func validSpeed(speed float64) bool {
	return !math.IsNaN(speed) &&
		!math.IsInf(speed, 0) &&
		speed >= MinSpeed &&
		speed <= MaxSpeed
}
