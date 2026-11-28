package app

import (
	"hash/fnv"
	"math"

	"occlusiondemo/internal/render"
	"occlusiondemo/internal/scene"
)

type historyRecord struct {
	Frame    int
	Culled   bool
	Bounds   render.ScreenBox
	NearZ    float64
	View     uint64
	Revision uint64
}

type History struct {
	MaxAge  int
	records map[int]historyRecord
}

func NewHistory(maxAge int) *History {
	return &History{MaxAge: maxAge, records: make(map[int]historyRecord)}
}

func (h *History) CanReuse(inst scene.Instance, bounds render.ScreenBox, frame int, view, revision uint64) (historyRecord, bool) {
	rec, ok := h.records[inst.ID]
	if !ok {
		return historyRecord{}, false
	}
	age := frame - rec.Frame
	if age <= 0 || age > h.MaxAge {
		return historyRecord{}, false
	}
	if inst.BornFrame >= frame {
		return historyRecord{}, false
	}
	if inst.BornFrame > rec.Frame {
		return historyRecord{}, false
	}
	if rec.View != view || rec.Revision != revision {
		return historyRecord{}, false
	}
	if math.Abs(rec.NearZ-bounds.NearZ) > 0.03 {
		return historyRecord{}, false
	}
	if absInt(rec.Bounds.MinX-bounds.MinX) > 1 ||
		absInt(rec.Bounds.MinY-bounds.MinY) > 1 ||
		absInt(rec.Bounds.MaxX-bounds.MaxX) > 1 ||
		absInt(rec.Bounds.MaxY-bounds.MaxY) > 1 {
		return historyRecord{}, false
	}
	return rec, true
}

func (h *History) Commit(entries map[int]historyRecord) {
	h.records = entries
}

func viewHash(cam render.Camera) uint64 {
	hash := fnv.New64a()
	values := []float64{
		cam.Eye.X, cam.Eye.Y, cam.Eye.Z,
		cam.Target.X, cam.Target.Y, cam.Target.Z,
		cam.FovY, float64(cam.Width), float64(cam.Height),
	}
	for _, value := range values {
		var bytes [8]byte
		bits := math.Float64bits(value)
		for i := 0; i < 8; i++ {
			bytes[i] = byte(bits >> (8 * i))
		}
		_, _ = hash.Write(bytes[:])
	}
	return hash.Sum64()
}

func revisionHash(env []scene.EnvObject) uint64 {
	hash := fnv.New64a()
	var bytes [8]byte
	for _, obj := range env {
		values := []float64{
			obj.Box.Min.X, obj.Box.Min.Y, obj.Box.Min.Z,
			obj.Box.Max.X, obj.Box.Max.Y, obj.Box.Max.Z,
		}
		for _, value := range values {
			bits := math.Float64bits(value)
			for i := 0; i < 8; i++ {
				bytes[i] = byte(bits >> (8 * i))
			}
			_, _ = hash.Write(bytes[:])
		}
	}
	return hash.Sum64()
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
