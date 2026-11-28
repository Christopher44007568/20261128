package replay

import (
	"strings"
	"testing"
	"time"
)

func TestRenderedPassesAreByteIdentical(t *testing.T) {
	first := mustPlay(t, DemoCommands(), 100*time.Millisecond, 20)
	second := mustPlay(t, DemoCommands(), 100*time.Millisecond, 20)

	firstRender := RenderPass(first)
	secondRender := RenderPass(second)
	if firstRender != secondRender {
		t.Fatal("rendered replay passes differ")
	}
	if !strings.Contains(firstRender, "frame snapshots") {
		t.Fatal("rendered pass is missing frame snapshots")
	}
	if !strings.Contains(firstRender, "event timeline") {
		t.Fatal("rendered pass is missing the event timeline")
	}
}

func TestRenderedSubmissionsExplainDuplicate(t *testing.T) {
	result := mustPlay(t, DemoCommands(), 100*time.Millisecond, 20)
	rendered := RenderSubmissions(result.Submissions)

	if !strings.Contains(rendered, "move-start") || !strings.Contains(rendered, "duplicate") {
		t.Fatalf("submission rendering does not explain the duplicate:\n%s", rendered)
	}
	if !strings.Contains(rendered, "first submission is kept") {
		t.Fatalf("submission rendering does not explain duplicate semantics:\n%s", rendered)
	}
}
