package svgscene

import (
	"fmt"
	"strconv"
	"strings"
)

// Segment keeps SVG path commands rather than baking the scene into pixels.
type Segment struct {
	Op   string    `json:"op"`
	Args []float64 `json:"args,omitempty"`
}

// Path is a resolution-independent SVG path.
type Path struct {
	Segments []Segment `json:"segments"`
}

func (p Path) Empty() bool { return len(p.Segments) == 0 }

func (p Path) SegmentCount() int { return len(p.Segments) }

func (p Path) Clone() Path {
	out := Path{Segments: make([]Segment, len(p.Segments))}
	for i, s := range p.Segments {
		out.Segments[i] = Segment{Op: s.Op, Args: append([]float64(nil), s.Args...)}
	}
	return out
}

func (p *Path) MoveTo(x, y float64) {
	p.Segments = append(p.Segments, Segment{Op: "M", Args: []float64{x, y}})
}

func (p *Path) LineTo(x, y float64) {
	p.Segments = append(p.Segments, Segment{Op: "L", Args: []float64{x, y}})
}

func (p *Path) CubicTo(x1, y1, x2, y2, x, y float64) {
	p.Segments = append(p.Segments, Segment{
		Op: "C", Args: []float64{x1, y1, x2, y2, x, y},
	})
}

func (p *Path) Close() {
	p.Segments = append(p.Segments, Segment{Op: "Z"})
}

// ParsePath parses the SVG path subset used by the converter.
func ParsePath(d string) (Path, error) {
	var p Path
	i := 0
	cmd := byte(0)
	for {
		skipPathSpace(d, &i)
		if i >= len(d) {
			break
		}
		if isCommand(d[i]) {
			cmd = d[i]
			i++
		} else if cmd == 0 {
			return Path{}, fmt.Errorf("path must start with a command")
		}
		if cmd == 'Z' || cmd == 'z' {
			p.Close()
			cmd = 0
			continue
		}
		n := commandArgs(cmd)
		if n == 0 {
			return Path{}, fmt.Errorf("unsupported path command %q", cmd)
		}
		first := true
		for {
			args := make([]float64, n)
			for j := range args {
				skipPathSpace(d, &i)
				v, next, err := readPathFloat(d, i)
				if err != nil {
					return Path{}, fmt.Errorf("command %c: %w", cmd, err)
				}
				args[j], i = v, next
			}
			op := cmd
			if !first && cmd == 'M' {
				op = 'L'
			} else if !first && cmd == 'm' {
				op = 'l'
			}
			p.Segments = append(p.Segments, Segment{Op: string(op), Args: args})
			first = false
			skipPathSpace(d, &i)
			if i >= len(d) || isCommand(d[i]) {
				break
			}
		}
	}
	return p, nil
}

func isCommand(c byte) bool {
	return strings.ContainsRune("MmLlHhVvCcSsQqTtAaZz", rune(c))
}

func commandArgs(c byte) int {
	switch c {
	case 'M', 'm', 'L', 'l', 'T', 't':
		return 2
	case 'H', 'h', 'V', 'v':
		return 1
	case 'C', 'c':
		return 6
	case 'S', 's', 'Q', 'q':
		return 4
	case 'A', 'a':
		return 7
	case 'Z', 'z':
		return 0
	default:
		return -1
	}
}

func skipPathSpace(s string, i *int) {
	for *i < len(s) {
		switch s[*i] {
		case ' ', '\t', '\r', '\n', ',':
			*i++
		default:
			return
		}
	}
}

func readPathFloat(s string, i int) (float64, int, error) {
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, start, fmt.Errorf("expected number at byte %d", start)
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		expDigits := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			expDigits++
		}
		if expDigits == 0 {
			return 0, start, fmt.Errorf("bad exponent at byte %d", start)
		}
	}
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil {
		return 0, start, err
	}
	return v, i, nil
}

func parseTransform(s string) (Matrix, error) {
	m := Identity
	i := 0
	for {
		skipPathSpace(s, &i)
		if i >= len(s) {
			break
		}
		start := i
		for i < len(s) && (s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
			i++
		}
		name := s[start:i]
		skipPathSpace(s, &i)
		if i >= len(s) || s[i] != '(' {
			return Matrix{}, fmt.Errorf("transform %q: expected '('", name)
		}
		close := strings.IndexByte(s[i:], ')')
		if close < 0 {
			return Matrix{}, fmt.Errorf("transform %q: missing ')'", name)
		}
		args, err := parseNumberList(s[i+1 : i+close])
		if err != nil {
			return Matrix{}, err
		}
		i += close + 1
		var t Matrix
		switch name {
		case "matrix":
			if len(args) != 6 {
				return Matrix{}, fmt.Errorf("matrix requires 6 arguments")
			}
			t = Matrix{args[0], args[1], args[2], args[3], args[4], args[5]}
		case "translate":
			if len(args) < 1 || len(args) > 2 {
				return Matrix{}, fmt.Errorf("translate requires 1 or 2 arguments")
			}
			y := 0.0
			if len(args) == 2 {
				y = args[1]
			}
			t = Translate(args[0], y)
		case "scale":
			if len(args) < 1 || len(args) > 2 {
				return Matrix{}, fmt.Errorf("scale requires 1 or 2 arguments")
			}
			y := args[0]
			if len(args) == 2 {
				y = args[1]
			}
			t = Scale(args[0], y)
		case "rotate":
			if len(args) != 1 && len(args) != 3 {
				return Matrix{}, fmt.Errorf("rotate requires 1 or 3 arguments")
			}
			t = Rotate(args[0])
			if len(args) == 3 {
				t = Translate(args[1], args[2]).Mul(t).Mul(Translate(-args[1], -args[2]))
			}
		case "skewX":
			if len(args) != 1 {
				return Matrix{}, fmt.Errorf("skewX requires 1 argument")
			}
			t = SkewX(args[0])
		case "skewY":
			if len(args) != 1 {
				return Matrix{}, fmt.Errorf("skewY requires 1 argument")
			}
			t = SkewY(args[0])
		default:
			return Matrix{}, fmt.Errorf("unsupported transform %q", name)
		}
		m = m.Mul(t)
	}
	return m, nil
}
