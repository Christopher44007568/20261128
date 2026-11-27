package main

import (
	"fmt"
	"sort"
)

const (
	OwnerFree     = -1 // cell not assigned to any light
	OwnerConflict = -3 // cell claimed by more than one light (allocation error)
)

// SlotRequest asks the atlas for a W x H shadow-map region for one light.
type SlotRequest struct {
	LightID int
	W, H    int
}

// Slot is a rectangular region of the atlas owned by one light.
// Fallback slots have no atlas region: the light renders without shadows.
type Slot struct {
	LightID  int
	X, Y     int
	W, H     int
	Fallback bool
}

// Atlas is a shared shadow-map texture. Depth holds shadow depth for every
// texel; Owner tags every texel with the light ID that owns it, which lets
// the renderer detect one light's shadow bleeding into another's slot.
type Atlas struct {
	W, H          int
	Depth         []float32
	Owner         []int
	Slots         map[int]Slot
	Errors        []string
	ForeignWrites int
}

func NewAtlas(w, h int) *Atlas {
	a := &Atlas{
		W: w, H: h,
		Depth: make([]float32, w*h),
		Owner: make([]int, w*h),
		Slots: make(map[int]Slot),
	}
	for i := range a.Depth {
		a.Depth[i] = 1
		a.Owner[i] = OwnerFree
	}
	return a
}

// Allocate packs all requests with a deterministic shelf packer: requests are
// sorted by light ID and placed left-to-right, top-to-bottom. The result is a
// pure function of the request set, so re-running with the same lights yields
// the identical layout (and therefore identical frames). Adding or removing
// lights may repack, which only affects frames rendered afterwards.
//
// Lights that do not fit get a fallback slot (no shadow) instead of
// overlapping a neighbour.
func (a *Atlas) Allocate(reqs []SlotRequest) {
	sorted := make([]SlotRequest, len(reqs))
	copy(sorted, reqs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].LightID < sorted[j].LightID })

	x, y, shelfH := 0, 0, 0
	for _, r := range sorted {
		if r.W > a.W || r.H > a.H {
			a.setFallback(r)
			continue
		}
		if x+r.W > a.W { // shelf full: move down
			x = 0
			y += shelfH
			shelfH = 0
		}
		if y+r.H > a.H { // atlas full: overflow fallback
			a.setFallback(r)
			continue
		}
		a.ForceSlot(Slot{LightID: r.LightID, X: x, Y: y, W: r.W, H: r.H})
		x += r.W
		if r.H > shelfH {
			shelfH = r.H
		}
	}
}

func (a *Atlas) setFallback(r SlotRequest) {
	a.Slots[r.LightID] = Slot{LightID: r.LightID, Fallback: true}
	a.Errors = append(a.Errors, fmt.Sprintf("light %d: %dx%d does not fit, fallback to no shadow", r.LightID, r.W, r.H))
}

// ForceSlot registers a slot and tags its texels with the light ID. Any texel
// already owned by another light is flagged as a conflict: this is the
// detection half of the "one light's shadow covers another's" bug.
func (a *Atlas) ForceSlot(s Slot) {
	a.Slots[s.LightID] = s
	for row := s.Y; row < s.Y+s.H; row++ {
		for col := s.X; col < s.X+s.W; col++ {
			idx := row*a.W + col
			switch a.Owner[idx] {
			case OwnerFree:
				a.Owner[idx] = s.LightID
			case s.LightID:
			default:
				a.Owner[idx] = OwnerConflict
			}
		}
	}
}

// CheckOverlaps reports every pair of slots whose rectangles intersect.
// Used to audit layouts produced by external (possibly buggy) allocators.
func (a *Atlas) CheckOverlaps() []string {
	var out []string
	ids := make([]int, 0, len(a.Slots))
	for id, s := range a.Slots {
		if !s.Fallback {
			ids = append(ids, id)
		}
	}
	sort.Ints(ids)
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			s, t := a.Slots[ids[i]], a.Slots[ids[j]]
			if s.X < t.X+t.W && t.X < s.X+s.W && s.Y < t.Y+t.H && t.Y < s.Y+s.H {
				out = append(out, fmt.Sprintf("slot overlap: light %d and light %d", ids[i], ids[j]))
			}
		}
	}
	return out
}

func (a *Atlas) SlotOf(lightID int) (Slot, bool) {
	s, ok := a.Slots[lightID]
	return s, ok
}

// RasterizeDepth renders triangle depth into a slot's viewport. Writes to
// texels owned by a different light are counted as foreign writes.
func (a *Atlas) RasterizeDepth(slot Slot, tris []Triangle, mvp Mat4) {
	vpX, vpY := float32(slot.X), float32(slot.Y)
	vpW, vpH := float32(slot.W), float32(slot.H)
	for _, t := range tris {
		var sv [3]screenVert
		okAll := true
		for i := 0; i < 3; i++ {
			s, ok := project(mvp, t[i], vpX, vpY, vpW, vpH)
			if !ok {
				okAll = false
				break
			}
			sv[i] = s
		}
		if !okAll {
			continue
		}
		minX := clampi(int(min3(sv[0].sx, sv[1].sx, sv[2].sx)), slot.X, slot.X+slot.W-1)
		maxX := clampi(int(max3(sv[0].sx, sv[1].sx, sv[2].sx))+1, slot.X, slot.X+slot.W-1)
		minY := clampi(int(min3(sv[0].sy, sv[1].sy, sv[2].sy)), slot.Y, slot.Y+slot.H-1)
		maxY := clampi(int(max3(sv[0].sy, sv[1].sy, sv[2].sy))+1, slot.Y, slot.Y+slot.H-1)
		for y := minY; y <= maxY; y++ {
			for x := minX; x <= maxX; x++ {
				px, py := float32(x)+0.5, float32(y)+0.5
				w0, w1, w2, ok := bary(px, py, sv[0], sv[1], sv[2])
				if !ok || w0 < 0 || w1 < 0 || w2 < 0 {
					continue
				}
				z := w0*sv[0].sz + w1*sv[1].sz + w2*sv[2].sz
				idx := y*a.W + x
				if z < a.Depth[idx] {
					a.Depth[idx] = z
					if a.Owner[idx] != slot.LightID {
						a.ForeignWrites++
					}
				}
			}
		}
	}
}
