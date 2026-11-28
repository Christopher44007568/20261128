package main

import (
	"image/color"
	"math"
	"math/rand"
)

type Config struct {
	Width, Height          int
	BrickW, BrickH, Mortar float64
}

type Brick struct {
	X, Y, W, H float64
	Col        color.RGBA
	Chips      [4]float64 // corner chip sizes: TL, TR, BR, BL
	Missing    bool
	Cracked    bool
	Course     int
	Idx        int
}

type Rubble struct {
	X, Y, W, H, Angle float64
	Col               color.RGBA
}

type Wall struct {
	Cfg    Config
	Seed   int64
	Bricks []*Brick
	grid   [][]*Brick
}

// NewWall builds a running-bond wall. Every random decision is derived from
// hash(seed, course, idx), so the same seed always yields the same wall.
func NewWall(cfg Config, seed int64) *Wall {
	w := &Wall{Cfg: cfg, Seed: seed}
	courseH := cfg.BrickH + cfg.Mortar
	courses := int((float64(cfg.Height) - cfg.Mortar) / courseH)
	for c := 0; c < courses; c++ {
		y := cfg.Mortar + float64(c)*courseH
		offset := 0.0
		if c%2 == 1 {
			offset = (cfg.BrickW + cfg.Mortar) / 2
		}
		x := cfg.Mortar - offset
		var row []*Brick
		for idx := 0; x < float64(cfg.Width)-cfg.Mortar; idx++ {
			rng := brickRNG(seed, c, idx)
			bw := cfg.BrickW * (0.90 + 0.20*rng.Float64())
			bh := cfg.BrickH * (0.86 + 0.14*rng.Float64())
			b := &Brick{
				X:      x + (rng.Float64()-0.5)*2.0,
				Y:      y + (cfg.BrickH-bh)/2 + (rng.Float64()-0.5)*1.5,
				W:      bw,
				H:      bh,
				Course: c,
				Idx:    idx,
			}
			b.Col = color.RGBA{
				clampByte(150 + 45*rng.Float64()),
				clampByte(58 + 30*rng.Float64()),
				clampByte(42 + 22*rng.Float64()),
				255,
			}
			for k := 0; k < 4; k++ {
				if rng.Float64() < 0.40 {
					chip := 2 + rng.Float64()*5
					b.Chips[k] = math.Min(chip, math.Min(bw*0.3, bh*0.45))
				}
			}
			row = append(row, b)
			x += bw + cfg.Mortar
		}
		w.grid = append(w.grid, row)
	}
	for _, row := range w.grid {
		w.Bricks = append(w.Bricks, row...)
	}
	return w
}

// supportMissing returns the fraction of b's width resting on missing bricks
// of the course directly below.
func supportMissing(below []*Brick, b *Brick) float64 {
	x0, x1 := b.X, b.X+b.W
	cov := 0.0
	for _, s := range below {
		if !s.Missing {
			continue
		}
		lo, hi := math.Max(x0, s.X), math.Min(x1, s.X+s.W)
		if hi > lo {
			cov += hi - lo
		}
	}
	return cov / b.W
}

func (w *Wall) nearMissing(b *Brick) bool {
	pad := w.Cfg.Mortar*2 + 2
	for _, o := range w.Bricks {
		if !o.Missing {
			continue
		}
		if b.X < o.X+o.W+pad && b.X+b.W+pad > o.X &&
			b.Y < o.Y+o.H+pad && b.Y+b.H+pad > o.Y {
			return true
		}
	}
	return false
}

// ApplyCollapse removes bricks inside a noise-modulated impact zone, then
// propagates the hole upward so no brick ever floats over missing support.
// It also cracks bricks at the hole rim and returns rubble for the base.
func (w *Wall) ApplyCollapse(seed int64, cx, cy, radius float64) []Rubble {
	for _, b := range w.Bricks {
		bx, by := b.X+b.W/2, b.Y+b.H/2
		d := math.Hypot(bx-cx, by-cy)
		n := valueNoise(seed+101, bx*0.04, by*0.04)
		if d < radius*(0.65+0.55*n) {
			b.Missing = true
		}
	}
	// Upward propagation: a brick whose support below is largely gone falls
	// too, so the damaged region is never penetrated by the next course.
	for c := 1; c < len(w.grid); c++ {
		for _, b := range w.grid[c] {
			if supportMissing(w.grid[c-1], b) > 0.30 {
				b.Missing = true
			}
		}
	}
	for _, b := range w.Bricks {
		if b.Missing || !w.nearMissing(b) {
			continue
		}
		if brickRNG(seed+303, b.Course, b.Idx).Float64() < 0.7 {
			b.Cracked = true
		}
	}
	rng := rand.New(rand.NewSource(seed + 909))
	n := 10 + rng.Intn(6)
	rubble := make([]Rubble, 0, n)
	for i := 0; i < n; i++ {
		rubble = append(rubble, Rubble{
			X:     cx + (rng.Float64()-0.5)*radius*1.8,
			Y:     float64(w.Cfg.Height) - 8 - rng.Float64()*44,
			W:     w.Cfg.BrickW * (0.45 + 0.5*rng.Float64()),
			H:     w.Cfg.BrickH * (0.55 + 0.45*rng.Float64()),
			Angle: (rng.Float64() - 0.5) * 1.2,
			Col: color.RGBA{
				clampByte(140 + 45*rng.Float64()),
				clampByte(55 + 28*rng.Float64()),
				clampByte(40 + 20*rng.Float64()),
				255,
			},
		})
	}
	return rubble
}
