package main

import (
	"fmt"
	"reflect"
)

// Divergence describes the first differing pixel in row-major order.
type Divergence struct {
	X, Y   int
	ColorA [4]byte
	ColorB [4]byte
	SeqA   int32
	SeqB   int32
}

// DiffResult aggregates the comparison of two runs.
type DiffResult struct {
	Identical   bool
	DiffPixels  int
	TotalPixels int
	First       *Divergence
	BBox        [4]int // minX, minY, maxX, maxY
	// Diff pixels owned per draw-call seq, per side.
	OwnedA map[int32]int
	OwnedB map[int32]int
	// Recorded-field equality.
	CameraEqual    bool
	LightEqual     bool
	MaterialsEqual bool
	InstancesEqual bool
	DrawOrderEqual bool
}

func Compare(a, b *RunDir) (*DiffResult, error) {
	ra, rb := a.Record, b.Record
	if ra.Width != rb.Width || ra.Height != rb.Height {
		return nil, fmt.Errorf("size mismatch: %dx%d vs %dx%d",
			ra.Width, ra.Height, rb.Width, rb.Height)
	}
	w, h := ra.Width, ra.Height
	res := &DiffResult{
		TotalPixels:    w * h,
		BBox:           [4]int{w, h, -1, -1},
		OwnedA:         map[int32]int{},
		OwnedB:         map[int32]int{},
		CameraEqual:    reflect.DeepEqual(ra.Camera, rb.Camera),
		LightEqual:     reflect.DeepEqual(ra.LightDir, rb.LightDir),
		MaterialsEqual: reflect.DeepEqual(ra.Materials, rb.Materials),
		InstancesEqual: reflect.DeepEqual(ra.Instances, rb.Instances),
		DrawOrderEqual: drawOrderEqual(ra.DrawOrder, rb.DrawOrder),
	}
	for idx := 0; idx < w*h; idx++ {
		off := idx * 4
		if equalPixel(a.Pixels[off:off+4], b.Pixels[off:off+4]) {
			continue
		}
		res.DiffPixels++
		x, y := idx%w, idx/w
		if res.First == nil {
			res.First = &Divergence{
				X: x, Y: y,
				ColorA: [4]byte{a.Pixels[off], a.Pixels[off+1], a.Pixels[off+2], a.Pixels[off+3]},
				ColorB: [4]byte{b.Pixels[off], b.Pixels[off+1], b.Pixels[off+2], b.Pixels[off+3]},
				SeqA:   a.Coverage[idx],
				SeqB:   b.Coverage[idx],
			}
		}
		if x < res.BBox[0] {
			res.BBox[0] = x
		}
		if y < res.BBox[1] {
			res.BBox[1] = y
		}
		if x > res.BBox[2] {
			res.BBox[2] = x
		}
		if y > res.BBox[3] {
			res.BBox[3] = y
		}
		res.OwnedA[a.Coverage[idx]]++
		res.OwnedB[b.Coverage[idx]]++
	}
	res.Identical = res.DiffPixels == 0
	return res, nil
}

func equalPixel(a, b []byte) bool {
	return a[0] == b[0] && a[1] == b[1] && a[2] == b[2] && a[3] == b[3]
}

func drawOrderEqual(a, b []DrawRecord) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Instance != b[i].Instance || a[i].Material != b[i].Material {
			return false
		}
	}
	return true
}

func drawCallLabel(rec *FrameRecord, seq int32) string {
	if seq < 0 {
		return "(background)"
	}
	for _, d := range rec.DrawOrder {
		if int32(d.Seq) == seq {
			return fmt.Sprintf("#%d %s/%s", d.Seq, d.Instance, d.Material)
		}
	}
	return fmt.Sprintf("#%d (?)", seq)
}
