package app

import (
	"testing"

	"occlusiondemo/internal/render"
	"occlusiondemo/internal/scene"
)

func TestNewObjectBypassesStaleHistoryEntry(t *testing.T) {
	history := NewHistory(2)
	bounds := render.ScreenBox{MinX: 10, MinY: 10, MaxX: 20, MaxY: 20, NearZ: 30}
	history.Commit(map[int]historyRecord{
		7: {Frame: 3, Culled: true, Bounds: bounds, NearZ: 30, View: 11, Revision: 22},
	})
	inst := scene.Instance{ID: 7, BornFrame: 4}
	if _, ok := history.CanReuse(inst, bounds, 4, 11, 22); ok {
		t.Fatal("newly born object reused a stale occluded history entry")
	}
}

func TestHistoryExpiresAfterMaxAge(t *testing.T) {
	history := NewHistory(2)
	bounds := render.ScreenBox{MinX: 10, MinY: 10, MaxX: 20, MaxY: 20, NearZ: 30}
	history.Commit(map[int]historyRecord{
		7: {Frame: 0, Culled: true, Bounds: bounds, NearZ: 30, View: 11, Revision: 22},
	})
	inst := scene.Instance{ID: 7, BornFrame: 0}
	if _, ok := history.CanReuse(inst, bounds, 2, 11, 22); !ok {
		t.Fatal("history should be reusable at the configured maximum age")
	}
	if _, ok := history.CanReuse(inst, bounds, 3, 11, 22); ok {
		t.Fatal("history must expire so an occluded result cannot persist forever")
	}
}

func TestHistoryInvalidatesOnBoundingBoxChange(t *testing.T) {
	history := NewHistory(2)
	oldBounds := render.ScreenBox{MinX: 10, MinY: 10, MaxX: 20, MaxY: 20, NearZ: 30}
	history.Commit(map[int]historyRecord{
		7: {Frame: 1, Culled: true, Bounds: oldBounds, NearZ: 30, View: 11, Revision: 22},
	})
	inst := scene.Instance{ID: 7, BornFrame: 0}
	moved := oldBounds
	moved.MinX += 8
	moved.MaxX += 8
	if _, ok := history.CanReuse(inst, moved, 2, 11, 22); ok {
		t.Fatal("moved object reused an unrelated history result")
	}
}
