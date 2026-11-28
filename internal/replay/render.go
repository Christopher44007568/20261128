package replay

import (
	"fmt"
	"math"
	"strings"
	"time"
)

func FormatDuration(duration time.Duration) string {
	switch {
	case duration == 0:
		return "0ms"
	case duration%time.Second == 0:
		return fmt.Sprintf("%ds", duration/time.Second)
	case duration%time.Millisecond == 0:
		return fmt.Sprintf("%dms", duration/time.Millisecond)
	default:
		return duration.String()
	}
}

func RenderSubmissions(submissions []Submission) string {
	var builder strings.Builder
	builder.WriteString("seq  id             due      status     reason\n")
	for _, submission := range submissions {
		fmt.Fprintf(
			&builder,
			"%-4d %-14s %-8s %-10s %s\n",
			submission.Sequence,
			submission.Command.ID,
			FormatDuration(submission.Command.Due),
			submission.Status,
			submission.Reason,
		)
	}
	return builder.String()
}

func RenderFrames(snapshots []Snapshot) string {
	var builder strings.Builder
	builder.WriteString("frame  present  scene   speed  paused  queue  track                 position\n")
	for _, snapshot := range snapshots {
		fmt.Fprintf(
			&builder,
			"%-6d %-8s %-7s %-6s %-7t %-6d %-21s %.2f\n",
			snapshot.Frame,
			FormatDuration(snapshot.PresentationTime),
			FormatDuration(snapshot.SceneTime),
			fmt.Sprintf("%.2fx", snapshot.Speed),
			snapshot.Paused,
			snapshot.QueueDepth,
			RenderTrack(snapshot.Position),
			snapshot.Position,
		)
	}
	return builder.String()
}

func RenderTimeline(events []TimelineEvent) string {
	var builder strings.Builder
	builder.WriteString("frame  present  scene   due      seq  command         kind    outcome          detail\n")
	for _, event := range events {
		fmt.Fprintf(
			&builder,
			"%-6d %-8s %-7s %-8s %-4d %-15s %-7s %-16s %s\n",
			event.Frame,
			FormatDuration(event.PresentationTime),
			FormatDuration(event.SceneTime),
			FormatDuration(event.Due),
			event.Sequence,
			event.CommandID,
			event.Kind,
			event.Outcome,
			event.Detail,
		)
	}
	return builder.String()
}

func RenderTrack(position float64) string {
	const width = 20
	character := byte('.')
	index := int(math.Round(position))
	if index < 0 {
		index = 0
		character = '<'
	}
	if index >= width {
		index = width - 1
		character = '>'
	}

	track := []byte(strings.Repeat(".", width))
	track[index] = character
	if character == '.' {
		track[index] = '@'
	}
	return "[" + string(track) + "]"
}

func RenderPass(result Result) string {
	var builder strings.Builder
	builder.WriteString("frame snapshots\n")
	builder.WriteString(RenderFrames(result.Snapshots))
	builder.WriteString("\nevent timeline\n")
	builder.WriteString(RenderTimeline(result.Timeline))
	return builder.String()
}
