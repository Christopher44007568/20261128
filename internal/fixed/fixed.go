// Package fixed implements the Q16.16 coordinates used by the rasterizer.
package fixed

import "math"

const (
	// FractionBits is the number of fractional bits in a Q16.16 value.
	FractionBits = 16
	// One is the fixed-point representation of 1.0.
	One = int64(1) << FractionBits

	minInt64 = math.MinInt32
	maxInt64 = math.MaxInt32
)

// Value is a signed Q16.16 fixed-point number.
type Value int32

// FromFloat converts v to Q16.16, rounding to nearest. Halfway cases round
// away from zero. Non-finite values are clamped to the representable range.
func FromFloat(v float64) Value {
	if math.IsNaN(v) {
		return 0
	}
	scaled := math.Round(v * float64(One))
	if scaled >= float64(maxInt64) {
		return Value(maxInt64)
	}
	if scaled <= float64(minInt64) {
		return Value(minInt64)
	}
	return Value(scaled)
}

// FromInt converts an integer to Q16.16.
func FromInt(v int) Value {
	return FromFloat(float64(v))
}

// Float64 returns the value as a float64.
func (v Value) Float64() float64 {
	return float64(v) / float64(One)
}

// Add returns a+b, saturating at the Q16.16 limits.
func Add(a, b Value) Value {
	sum := int64(a) + int64(b)
	if sum > maxInt64 {
		return Value(maxInt64)
	}
	if sum < minInt64 {
		return Value(minInt64)
	}
	return Value(sum)
}

// Sub returns a-b, saturating at the Q16.16 limits.
func Sub(a, b Value) Value {
	diff := int64(a) - int64(b)
	if diff > maxInt64 {
		return Value(maxInt64)
	}
	if diff < minInt64 {
		return Value(minInt64)
	}
	return Value(diff)
}

// Point is an integer pixel coordinate in Q16.16 space.
type Point struct {
	X Value
	Y Value
}
