package replay

import "time"

// DemoCommands exercises pause, resume, speed changes, overlapping tweens,
// and idempotent submission. move-start is intentionally submitted twice.
func DemoCommands() []Command {
	const ms = time.Millisecond
	return []Command{
		{ID: "move-start", Due: 0 * ms, Kind: CommandMove, Distance: 2, Duration: 400 * ms},
		{ID: "move-start", Due: 100 * ms, Kind: CommandMove, Distance: 99, Duration: 400 * ms},
		{ID: "move-boost", Due: 200 * ms, Kind: CommandMove, Distance: 3, Duration: 400 * ms},
		{ID: "pause-primary", Due: 600 * ms, Kind: CommandPause},
		{ID: "pause-repeat", Due: 700 * ms, Kind: CommandPause},
		{ID: "speed-2x", Due: 700 * ms, Kind: CommandSpeed, Speed: 2},
		{ID: "resume-primary", Due: 800 * ms, Kind: CommandResume},
		{ID: "speed-half", Due: 1200 * ms, Kind: CommandSpeed, Speed: 0.5},
		{ID: "move-final", Due: 1400 * ms, Kind: CommandMove, Distance: -1, Duration: 400 * ms},
	}
}
