package replay

import (
	"errors"
	"fmt"
	"time"
)

type Snapshot struct {
	Frame            int
	PresentationTime time.Duration
	SceneTime        time.Duration
	Position         float64
	Paused           bool
	Speed            float64
	QueueDepth       int
}

type TimelineEvent struct {
	Frame            int
	PresentationTime time.Duration
	SceneTime        time.Duration
	Due              time.Duration
	Sequence         int
	CommandID        string
	Kind             CommandKind
	Outcome          string
	Detail           string
}

type Result struct {
	Snapshots   []Snapshot
	Timeline    []TimelineEvent
	Submissions []Submission
}

type tweenState struct {
	from     float64
	to       float64
	elapsed  time.Duration
	duration time.Duration
}

type Engine struct {
	frameInterval time.Duration
	clock         *Clock
	queue         *CommandQueue

	frame        int
	presentation time.Duration
	position     float64
	tween        *tweenState
	snapshots    []Snapshot
	timeline     []TimelineEvent
}

func NewEngine(frameInterval time.Duration, clock *Clock, queue *CommandQueue) (*Engine, error) {
	if frameInterval <= 0 {
		return nil, errors.New("frame interval must be greater than zero")
	}
	if clock == nil {
		return nil, errors.New("clock must not be nil")
	}
	if queue == nil {
		return nil, errors.New("command queue must not be nil")
	}
	return &Engine{
		frameInterval: frameInterval,
		clock:         clock,
		queue:         queue,
	}, nil
}

// Run records frameCount snapshots, including frame zero. Every frame keeps
// the same presentation interval; pause and speed only alter scene time.
func (e *Engine) Run(frameCount int) error {
	if frameCount <= 0 {
		return errors.New("frame count must be greater than zero")
	}

	e.processDue(0, 0)
	e.recordSnapshot()

	for frame := 1; frame < frameCount; frame++ {
		e.frame = frame
		e.presentation = time.Duration(frame) * e.frameInterval
		sceneDelta := e.clock.Advance(e.frameInterval)
		e.advanceTween(sceneDelta)
		e.processDue(e.presentation, e.clock.Now())
		e.recordSnapshot()
	}
	return nil
}

func (e *Engine) Result() Result {
	return Result{
		Snapshots:   append([]Snapshot(nil), e.snapshots...),
		Timeline:    append([]TimelineEvent(nil), e.timeline...),
		Submissions: e.queue.Submissions(),
	}
}

func (e *Engine) processDue(presentation, sceneTime time.Duration) {
	for _, queued := range e.queue.PopDue(presentation) {
		event := TimelineEvent{
			Frame:            e.frame,
			PresentationTime: presentation,
			SceneTime:        sceneTime,
			Due:              queued.Command.Due,
			Sequence:         queued.Sequence,
			CommandID:        queued.Command.ID,
			Kind:             queued.Command.Kind,
		}
		e.applyCommand(queued.Command, &event)
		e.timeline = append(e.timeline, event)
	}
}

func (e *Engine) applyCommand(command Command, event *TimelineEvent) {
	switch command.Kind {
	case CommandPause:
		if e.clock.Pause() {
			event.Outcome = "paused"
			event.Detail = "scene clock stopped; presentation frames continue"
		} else {
			event.Outcome = "no-op"
			event.Detail = "already paused"
		}
	case CommandResume:
		if e.clock.Resume() {
			event.Outcome = "resumed"
			event.Detail = fmt.Sprintf("scene clock running at %.2fx", e.clock.Speed())
		} else {
			event.Outcome = "no-op"
			event.Detail = "already running"
		}
	case CommandSpeed:
		previous := e.clock.Speed()
		_ = e.clock.SetSpeed(command.Speed)
		event.Outcome = "speed changed"
		event.Detail = fmt.Sprintf("%.2fx -> %.2fx", previous, e.clock.Speed())
	case CommandMove:
		e.applyMove(command, event)
	}
}

func (e *Engine) applyMove(command Command, event *TimelineEvent) {
	from := e.position
	replaced := e.tween != nil
	target := from + command.Distance

	if command.Duration == 0 {
		e.position = target
		e.tween = nil
		event.Outcome = "moved instantly"
		event.Detail = fmt.Sprintf("position %.2f -> %.2f", from, target)
		return
	}

	e.tween = &tweenState{
		from:     from,
		to:       target,
		duration: command.Duration,
	}
	event.Outcome = "tween started"
	event.Detail = fmt.Sprintf("position %.2f -> %.2f over %s", from, target, command.Duration)
	if replaced {
		event.Detail += "; replaced the active tween"
	}
	if e.clock.Paused() {
		event.Detail += "; scene time is paused"
	}
}

func (e *Engine) advanceTween(sceneDelta time.Duration) {
	if sceneDelta <= 0 || e.tween == nil {
		return
	}

	e.tween.elapsed += sceneDelta
	if e.tween.elapsed >= e.tween.duration {
		e.position = e.tween.to
		e.tween = nil
		return
	}

	progress := float64(e.tween.elapsed) / float64(e.tween.duration)
	e.position = e.tween.from + (e.tween.to-e.tween.from)*progress
}

func (e *Engine) recordSnapshot() {
	e.snapshots = append(e.snapshots, Snapshot{
		Frame:            e.frame,
		PresentationTime: e.presentation,
		SceneTime:        e.clock.Now(),
		Position:         e.position,
		Paused:           e.clock.Paused(),
		Speed:            e.clock.Speed(),
		QueueDepth:       e.queue.Len(),
	})
}

// Play submits a fixed command stream to a fresh clock and queue, then runs a
// deterministic replay. Calling Play again with the same arguments must
// produce an identical Result.
func Play(commands []Command, frameInterval time.Duration, frameCount int) (Result, error) {
	if frameInterval <= 0 {
		return Result{}, errors.New("frame interval must be greater than zero")
	}

	queue := NewCommandQueue()
	for _, command := range commands {
		if _, err := queue.Submit(command); err != nil {
			return Result{}, fmt.Errorf("submit command %q: %w", command.ID, err)
		}
	}

	engine, err := NewEngine(frameInterval, NewClock(), queue)
	if err != nil {
		return Result{}, err
	}
	if err := engine.Run(frameCount); err != nil {
		return Result{}, err
	}
	return engine.Result(), nil
}

func CompareResults(first, second Result) error {
	if len(first.Snapshots) != len(second.Snapshots) {
		return fmt.Errorf("snapshot count differs: %d != %d", len(first.Snapshots), len(second.Snapshots))
	}
	for i := range first.Snapshots {
		if first.Snapshots[i] != second.Snapshots[i] {
			return fmt.Errorf("snapshot %d differs: %+v != %+v", i, first.Snapshots[i], second.Snapshots[i])
		}
	}
	if len(first.Timeline) != len(second.Timeline) {
		return fmt.Errorf("timeline event count differs: %d != %d", len(first.Timeline), len(second.Timeline))
	}
	for i := range first.Timeline {
		if first.Timeline[i] != second.Timeline[i] {
			return fmt.Errorf("timeline event %d differs: %+v != %+v", i, first.Timeline[i], second.Timeline[i])
		}
	}
	if len(first.Submissions) != len(second.Submissions) {
		return fmt.Errorf("submission count differs: %d != %d", len(first.Submissions), len(second.Submissions))
	}
	for i := range first.Submissions {
		if first.Submissions[i] != second.Submissions[i] {
			return fmt.Errorf("submission %d differs: %+v != %+v", i, first.Submissions[i], second.Submissions[i])
		}
	}
	return nil
}
