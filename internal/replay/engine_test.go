package replay

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDemoReplayIsDeterministicAcrossRuns(t *testing.T) {
	first, err := Play(DemoCommands(), 100*time.Millisecond, 20)
	if err != nil {
		t.Fatalf("first Play: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	second, err := Play(DemoCommands(), 100*time.Millisecond, 20)
	if err != nil {
		t.Fatalf("second Play: %v", err)
	}

	if err := CompareResults(first, second); err != nil {
		t.Fatalf("two deterministic passes differ: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("full replay results should be deeply equal")
	}
}

func TestFramesKeepFixedPresentationCadence(t *testing.T) {
	result := mustPlay(t, []Command{
		{ID: "pause", Due: 100 * time.Millisecond, Kind: CommandPause},
		{ID: "resume", Due: 300 * time.Millisecond, Kind: CommandResume},
	}, 100*time.Millisecond, 6)

	for frame, snapshot := range result.Snapshots {
		want := time.Duration(frame) * 100 * time.Millisecond
		if snapshot.PresentationTime != want {
			t.Fatalf("frame %d presentation time = %s, want %s", frame, snapshot.PresentationTime, want)
		}
	}
}

func TestPauseFreezesSceneTimeButNotFrames(t *testing.T) {
	result := mustPlay(t, []Command{
		{ID: "pause", Due: 100 * time.Millisecond, Kind: CommandPause},
		{ID: "resume", Due: 300 * time.Millisecond, Kind: CommandResume},
	}, 100*time.Millisecond, 6)

	snapshots := result.Snapshots
	if !snapshots[1].Paused || !snapshots[2].Paused {
		t.Fatal("frames 1 and 2 should be paused")
	}
	if snapshots[1].SceneTime != 100*time.Millisecond ||
		snapshots[2].SceneTime != 100*time.Millisecond ||
		snapshots[3].SceneTime != 100*time.Millisecond {
		t.Fatalf("scene time should freeze at 100ms during pause: %+v", snapshots)
	}
	if snapshots[3].Paused {
		t.Fatal("frame 3 should be resumed")
	}
	if snapshots[4].SceneTime != 200*time.Millisecond {
		t.Fatalf("frame 4 scene time = %s, want 200ms", snapshots[4].SceneTime)
	}
}

func TestSpeedChangesSceneAdvanceNotFrameInterval(t *testing.T) {
	result := mustPlay(t, []Command{
		{ID: "fast", Due: 100 * time.Millisecond, Kind: CommandSpeed, Speed: 2},
	}, 100*time.Millisecond, 4)

	gotScene := []time.Duration{
		result.Snapshots[0].SceneTime,
		result.Snapshots[1].SceneTime,
		result.Snapshots[2].SceneTime,
		result.Snapshots[3].SceneTime,
	}
	wantScene := []time.Duration{0, 100 * time.Millisecond, 300 * time.Millisecond, 500 * time.Millisecond}
	if !reflect.DeepEqual(gotScene, wantScene) {
		t.Fatalf("scene times = %v, want %v", gotScene, wantScene)
	}
	for frame, snapshot := range result.Snapshots {
		want := time.Duration(frame) * 100 * time.Millisecond
		if snapshot.PresentationTime != want {
			t.Fatalf("frame %d presentation time = %s, want %s", frame, snapshot.PresentationTime, want)
		}
	}
}

func TestCommandBetweenFramesRunsAtNextFrame(t *testing.T) {
	result := mustPlay(t, []Command{
		{ID: "between", Due: 150 * time.Millisecond, Kind: CommandPause},
	}, 100*time.Millisecond, 4)

	if len(result.Timeline) != 1 {
		t.Fatalf("timeline event count = %d, want 1", len(result.Timeline))
	}
	event := result.Timeline[0]
	if event.Due != 150*time.Millisecond || event.PresentationTime != 200*time.Millisecond || event.Frame != 2 {
		t.Fatalf("event = %+v, want due 150ms executed at frame 2 / 200ms", event)
	}
}

func TestRepeatedSubmissionDoesNotChangeReplayState(t *testing.T) {
	original := []Command{
		{ID: "move", Due: 0, Kind: CommandMove, Distance: 5, Duration: 500 * time.Millisecond},
	}
	repeated := append([]Command(nil), original...)
	repeated = append(repeated, Command{
		ID: "move", Due: 200 * time.Millisecond, Kind: CommandMove, Distance: 99, Duration: time.Second,
	})

	withDuplicate := mustPlay(t, repeated, 100*time.Millisecond, 10)
	withoutDuplicate := mustPlay(t, original, 100*time.Millisecond, 10)

	if !reflect.DeepEqual(withDuplicate.Snapshots, withoutDuplicate.Snapshots) {
		t.Fatal("duplicate submission changed frame snapshots")
	}
	if !reflect.DeepEqual(withDuplicate.Timeline, withoutDuplicate.Timeline) {
		t.Fatal("duplicate submission changed the execution timeline")
	}
	if len(withDuplicate.Submissions) != 2 || withDuplicate.Submissions[1].Status != SubmissionDuplicate {
		t.Fatalf("submissions = %+v, want a visible duplicate record", withDuplicate.Submissions)
	}
}

func TestRepeatedPauseIsExplainedAsNoOp(t *testing.T) {
	result := mustPlay(t, []Command{
		{ID: "pause-1", Due: 100 * time.Millisecond, Kind: CommandPause},
		{ID: "pause-2", Due: 200 * time.Millisecond, Kind: CommandPause},
	}, 100*time.Millisecond, 4)

	if len(result.Timeline) != 2 {
		t.Fatalf("timeline event count = %d, want 2", len(result.Timeline))
	}
	if result.Timeline[1].Outcome != "no-op" || !strings.Contains(result.Timeline[1].Detail, "already paused") {
		t.Fatalf("second pause event = %+v, want explained no-op", result.Timeline[1])
	}
}

func TestMoveWhilePausedStartsButSceneStaysFrozen(t *testing.T) {
	result := mustPlay(t, []Command{
		{ID: "pause", Due: 0, Kind: CommandPause},
		{ID: "move", Due: 0, Kind: CommandMove, Distance: 4, Duration: 400 * time.Millisecond},
		{ID: "resume", Due: 300 * time.Millisecond, Kind: CommandResume},
	}, 100*time.Millisecond, 5)

	if result.Snapshots[2].Position != 0 || result.Snapshots[2].SceneTime != 0 {
		t.Fatalf("paused move advanced scene: %+v", result.Snapshots[2])
	}
	if result.Snapshots[4].SceneTime != 100*time.Millisecond || result.Snapshots[4].Position != 1 {
		t.Fatalf("resumed move state = %+v, want scene 100ms / position 1", result.Snapshots[4])
	}
}

func TestCompareResultsDetectsSnapshotDifference(t *testing.T) {
	first := mustPlay(t, DemoCommands(), 100*time.Millisecond, 5)
	second := first
	second.Snapshots = append([]Snapshot(nil), first.Snapshots...)
	second.Snapshots[2].Position += 1

	if err := CompareResults(first, second); err == nil {
		t.Fatal("CompareResults accepted different snapshots")
	}
}

func TestPlayRejectsInvalidCommand(t *testing.T) {
	_, err := Play([]Command{{ID: "bad", Due: 0, Kind: CommandSpeed, Speed: 0}}, 100*time.Millisecond, 1)
	if err == nil {
		t.Fatal("Play accepted an invalid speed")
	}
}

func mustPlay(t *testing.T, commands []Command, interval time.Duration, frames int) Result {
	t.Helper()
	result, err := Play(commands, interval, frames)
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	return result
}
