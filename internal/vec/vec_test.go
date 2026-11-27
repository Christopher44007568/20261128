package vec

import "testing"

func TestVectorOps(t *testing.T) {
	a := New(1, 2, 3)
	b := New(4, 5, 6)
	if got := a.Dot(b); got != 32 {
		t.Fatalf("dot = %v, want 32", got)
	}
	cross := a.Cross(b)
	want := New(-3, 6, -3)
	if cross != want {
		t.Fatalf("cross = %v, want %v", cross, want)
	}
	n := New(0, 3, 4).Normalize()
	if got := n.Len(); got < 0.999 || got > 1.001 {
		t.Fatalf("normalized length = %v, want 1", got)
	}
}

func TestSmoothstep(t *testing.T) {
	if got := Smoothstep(0, 1, 0); got != 0 {
		t.Fatalf("smoothstep at low edge = %v, want 0", got)
	}
	if got := Smoothstep(0, 1, 1); got != 1 {
		t.Fatalf("smoothstep at high edge = %v, want 1", got)
	}
	got := Smoothstep(0, 1, 0.5)
	if got <= 0 || got >= 1 {
		t.Fatalf("smoothstep midpoint %v out of range", got)
	}
}

func TestLuminance(t *testing.T) {
	white := New(1, 1, 1)
	if got := white.Luminance(); got < 0.99 || got > 1.01 {
		t.Fatalf("white luminance = %v, want 1", got)
	}
	green := New(0, 1, 0)
	if got := green.Luminance(); got <= 0.5 || got >= 0.9 {
		t.Fatalf("green luminance %v outside expected band", got)
	}
}
