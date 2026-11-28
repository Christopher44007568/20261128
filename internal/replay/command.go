package replay

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type CommandKind string

const (
	CommandMove   CommandKind = "move"
	CommandPause  CommandKind = "pause"
	CommandResume CommandKind = "resume"
	CommandSpeed  CommandKind = "speed"
)

// Command is one item in the fixed replay stream. Due is presentation time,
// independent of pause and speed, so control commands can still resume a
// paused replay.
type Command struct {
	ID       string
	Due      time.Duration
	Kind     CommandKind
	Distance float64
	Duration time.Duration
	Speed    float64
}

type SubmissionStatus string

const (
	SubmissionAccepted  SubmissionStatus = "accepted"
	SubmissionDuplicate SubmissionStatus = "duplicate"
)

type Submission struct {
	Sequence int
	Command  Command
	Status   SubmissionStatus
	Reason   string
}

type queuedCommand struct {
	sequence int
	command  Command
}

// CommandQueue provides stable ordering by (due time, submission sequence)
// and idempotent submission by command ID.
type CommandQueue struct {
	items       []queuedCommand
	seen        map[string]struct{}
	submissions []Submission
	nextSeq     int
}

func NewCommandQueue() *CommandQueue {
	return &CommandQueue{seen: make(map[string]struct{})}
}

func (q *CommandQueue) Submit(command Command) (Submission, error) {
	if err := validateCommand(command); err != nil {
		return Submission{}, err
	}

	sequence := q.nextSeq
	q.nextSeq++
	submission := Submission{
		Sequence: sequence,
		Command:  command,
		Status:   SubmissionAccepted,
	}

	if _, exists := q.seen[command.ID]; exists {
		submission.Status = SubmissionDuplicate
		submission.Reason = "command ID was already submitted; the first submission is kept"
		q.submissions = append(q.submissions, submission)
		return submission, nil
	}

	q.seen[command.ID] = struct{}{}
	q.items = append(q.items, queuedCommand{sequence: sequence, command: command})
	sort.SliceStable(q.items, func(i, j int) bool {
		if q.items[i].command.Due != q.items[j].command.Due {
			return q.items[i].command.Due < q.items[j].command.Due
		}
		return q.items[i].sequence < q.items[j].sequence
	})
	q.submissions = append(q.submissions, submission)
	return submission, nil
}

func (q *CommandQueue) PopDue(at time.Duration) []QueuedCommand {
	index := 0
	for index < len(q.items) && q.items[index].command.Due <= at {
		index++
	}
	if index == 0 {
		return nil
	}

	due := make([]QueuedCommand, index)
	for i := 0; i < index; i++ {
		due[i] = QueuedCommand{
			Sequence: q.items[i].sequence,
			Command:  q.items[i].command,
		}
	}
	q.items = append([]queuedCommand(nil), q.items[index:]...)
	return due
}

func (q *CommandQueue) Len() int {
	return len(q.items)
}

func (q *CommandQueue) Submissions() []Submission {
	return append([]Submission(nil), q.submissions...)
}

type QueuedCommand struct {
	Sequence int
	Command  Command
}

func validateCommand(command Command) error {
	if strings.TrimSpace(command.ID) == "" {
		return errors.New("command ID must not be empty")
	}
	if command.Due < 0 {
		return fmt.Errorf("command %q has negative due time", command.ID)
	}

	switch command.Kind {
	case CommandMove:
		if math.IsNaN(command.Distance) || math.IsInf(command.Distance, 0) {
			return fmt.Errorf("move command %q has invalid distance", command.ID)
		}
		if command.Duration < 0 {
			return fmt.Errorf("move command %q has negative duration", command.ID)
		}
		if command.Speed != 0 {
			return fmt.Errorf("move command %q has unrelated speed set", command.ID)
		}
	case CommandPause, CommandResume:
		if command.Duration != 0 || command.Distance != 0 || command.Speed != 0 {
			return fmt.Errorf("%s command %q has unrelated fields set", command.Kind, command.ID)
		}
	case CommandSpeed:
		if !validSpeed(command.Speed) {
			return fmt.Errorf("speed command %q: %w", command.ID, ErrInvalidSpeed)
		}
		if command.Duration != 0 || command.Distance != 0 {
			return fmt.Errorf("speed command %q has unrelated fields set", command.ID)
		}
	default:
		return fmt.Errorf("command %q has unknown kind %q", command.ID, command.Kind)
	}
	return nil
}
