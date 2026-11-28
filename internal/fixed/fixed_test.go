package fixed

import "testing"

func TestFromFloatRoundsToNearest(t *testing.T) {
	tests := []struct {
		name string
		in   float64
		want Value
	}{
		{name: "zero", in: 0, want: 0},
		{name: "one", in: 1, want: Value(One)},
		{name: "positive fraction", in: 0.25, want: Value(One / 4)},
		{name: "negative fraction", in: -0.25, want: Value(-One / 4)},
		{name: "positive half unit", in: 1.0 / (2 * float64(One)), want: 1},
		{name: "negative half unit", in: -1.0 / (2 * float64(One)), want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromFloat(tt.in); got != tt.want {
				t.Fatalf("FromFloat(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestFromFloatClamps(t *testing.T) {
	if got := FromFloat(1e30); got != Value(maxInt64) {
		t.Fatalf("large value = %d, want %d", got, maxInt64)
	}
	if got := FromFloat(-1e30); got != Value(minInt64) {
		t.Fatalf("small value = %d, want %d", got, minInt64)
	}
}

func TestArithmeticSaturates(t *testing.T) {
	if got := Add(Value(maxInt64), 1); got != Value(maxInt64) {
		t.Fatalf("Add overflow = %d, want %d", got, maxInt64)
	}
	if got := Sub(Value(minInt64), 1); got != Value(minInt64) {
		t.Fatalf("Sub underflow = %d, want %d", got, minInt64)
	}
}
