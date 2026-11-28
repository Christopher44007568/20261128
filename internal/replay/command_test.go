package replay

import (
	"testing"
	"time"
)

func TestCommandQueueUsesStableDueOrder(t *testing.T) {
	queue := NewCommandQueue()
	commands := []Command{
		{ID: "later", Due: 200 * time.Millisecond, Kind: CommandPause},
		{ID: "first-at-100", Due: 100 * time.Millisecond, Kind: CommandResume},
		{ID: "second-at-100", Due: 100 * time.Millisecond, Kind: CommandPause},
	}
	for _, command := range commands {
		if _, err := queue.Submit(command); err != nil {
			t.Fatalf("Submit(%q): %v", command.ID, err)
		}
	}

	got := queue.PopDue(100 * time.Millisecond)
	if len(got) != 2 {
		t.Fatalf("due command count = %d, want 2", len(got))
	}
	if got[0].Command.ID != "first-at-100" || got[1].Command.ID != "second-at-100" {
		t.Fatalf("due order = [%s %s], want submission order", got[0].Command.ID, got[1].Command.ID)
	}
	if queue.Len() != 1 {
		t.Fatalf("remaining queue length = %d, want 1", queue.Len())
	}
}

func TestCommandQueueIgnoresDuplicateID(t *testing.T) {
	queue := NewCommandQueue()
	first := Command{ID: "same", Due: 100 * time.Millisecond, Kind: CommandMove, Distance: 1}
	duplicate := Command{ID: "same", Due: 0, Kind: CommandMove, Distance: 99}

	firstResult, err := queue.Submit(first)
	if err != nil {
		t.Fatalf("first Submit: %v", err)
	}
	duplicateResult, err := queue.Submit(duplicate)
	if err != nil {
		t.Fatalf("duplicate Submit: %v", err)
	}

	if firstResult.Status != SubmissionAccepted {
		t.Fatalf("first status = %s, want accepted", firstResult.Status)
	}
	if duplicateResult.Status != SubmissionDuplicate {
		t.Fatalf("duplicate status = %s, want duplicate", duplicateResult.Status)
	}
	if duplicateResult.Reason == "" {
		t.Fatal("duplicate submission should explain the result")
	}
	if queue.Len() != 1 {
		t.Fatalf("queue length = %d, want 1", queue.Len())
	}

	due := queue.PopDue(time.Second)
	if len(due) != 1 || due[0].Command.Distance != 1 {
		t.Fatalf("queued command = %+v, want the first submission", due)
	}
}

func TestCommandValidation(t *testing.T) {
	tests := []Command{
		{ID: "", Due: 0, Kind: CommandPause},
		{ID: "negative-due", Due: -time.Millisecond, Kind: CommandPause},
		{ID: "unknown", Due: 0, Kind: "jump"},
		{ID: "bad-speed", Due: 0, Kind: CommandSpeed, Speed: 0},
		{ID: "speed-extra", Due: 0, Kind: CommandSpeed, Speed: 2, Distance: 1},
		{ID: "move-extra", Due: 0, Kind: CommandMove, Distance: 1, Speed: 2},
		{ID: "pause-extra", Due: 0, Kind: CommandPause, Duration: time.Second},
	}
	for _, command := range tests {
		if err := validateCommand(command); err == nil {
			t.Fatalf("validateCommand(%+v) succeeded, want error", command)
		}
	}
}
