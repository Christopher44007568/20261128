package svgscene

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var namedColors = map[string]Color{
	"black":       {0, 0, 0, 1},
	"white":       {1, 1, 1, 1},
	"red":         {1, 0, 0, 1},
	"green":       {0, 128.0 / 255, 0, 1},
	"blue":        {0, 0, 1, 1},
	"yellow":      {1, 1, 0, 1},
	"gray":        {128.0 / 255, 128.0 / 255, 128.0 / 255, 1},
	"grey":        {128.0 / 255, 128.0 / 255, 128.0 / 255, 1},
	"silver":      {192.0 / 255, 192.0 / 255, 192.0 / 255, 1},
	"navy":        {0, 0, 128.0 / 255, 1},
	"teal":        {0, 128.0 / 255, 128.0 / 255, 1},
	"aqua":        {0, 1, 1, 1},
	"cyan":        {0, 1, 1, 1},
	"lime":        {0, 1, 0, 1},
	"maroon":      {128.0 / 255, 0, 0, 1},
	"olive":       {128.0 / 255, 128.0 / 255, 0, 1},
	"purple":      {128.0 / 255, 0, 128.0 / 255, 1},
	"fuchsia":     {1, 0, 1, 1},
	"magenta":     {1, 0, 1, 1},
	"orange":      {1, 165.0 / 255, 0, 1},
	"transparent": {0, 0, 0, 0},
}

func ParseColor(s string) (Color, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if c, ok := namedColors[s]; ok {
		return c, nil
	}
	if strings.HasPrefix(s, "#") {
		h := strings.TrimPrefix(s, "#")
		if len(h) != 3 && len(h) != 4 && len(h) != 6 && len(h) != 8 {
			return Color{}, fmt.Errorf("invalid hex color %q", s)
		}
		if len(h) == 3 || len(h) == 4 {
			var expanded strings.Builder
			for _, r := range h {
				expanded.WriteRune(r)
				expanded.WriteRune(r)
			}
			h = expanded.String()
		}
		values := make([]float64, len(h)/2)
		for i := range values {
			v, err := strconv.ParseUint(h[i*2:i*2+2], 16, 8)
			if err != nil {
				return Color{}, fmt.Errorf("invalid hex color %q", s)
			}
			values[i] = float64(v) / 255
		}
		c := Color{values[0], values[1], values[2], 1}
		if len(values) == 4 {
			c.A = values[3]
		}
		return c, nil
	}
	if strings.HasPrefix(s, "rgb(") || strings.HasPrefix(s, "rgba(") {
		open := strings.IndexByte(s, '(')
		close := strings.LastIndexByte(s, ')')
		if open < 0 || close < open {
			return Color{}, fmt.Errorf("invalid rgb color %q", s)
		}
		body := strings.ReplaceAll(s[open+1:close], "/", " ")
		fields := strings.FieldsFunc(body, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t'
		})
		if len(fields) != 3 && len(fields) != 4 {
			return Color{}, fmt.Errorf("invalid rgb color %q", s)
		}
		values := make([]float64, 3)
		for i := 0; i < 3; i++ {
			values[i] = parseColorComponent(fields[i])
		}
		a := 1.0
		if len(fields) == 4 {
			a = parseColorComponent(fields[3])
		}
		return Color{values[0], values[1], values[2], clamp01(a)}, nil
	}
	if strings.HasPrefix(s, "hsl(") || strings.HasPrefix(s, "hsla(") {
		open := strings.IndexByte(s, '(')
		close := strings.LastIndexByte(s, ')')
		if open < 0 || close < open {
			return Color{}, fmt.Errorf("invalid hsl color %q", s)
		}
		body := strings.ReplaceAll(s[open+1:close], "/", " ")
		fields := strings.FieldsFunc(body, func(r rune) bool {
			return r == ',' || r == ' ' || r == '\t'
		})
		if len(fields) != 3 && len(fields) != 4 {
			return Color{}, fmt.Errorf("invalid hsl color %q", s)
		}
		h, _ := strconv.ParseFloat(strings.TrimSuffix(fields[0], "deg"), 64)
		sat := parseColorComponent(fields[1])
		light := parseColorComponent(fields[2])
		c := hslToRGB(h, sat, light)
		if len(fields) == 4 {
			c.A = parseColorComponent(fields[3])
		}
		return c, nil
	}
	return Color{}, fmt.Errorf("unsupported color %q", s)
}

func parseColorComponent(s string) float64 {
	if strings.HasSuffix(s, "%") {
		v, _ := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
		return clamp01(v / 100)
	}
	v, _ := strconv.ParseFloat(s, 64)
	if v > 1 {
		v /= 255
	}
	return clamp01(v)
}

func parsePaint(s string) (Paint, Color, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.EqualFold(s, "none") {
		return NoPaint, Transparent, nil
	}
	if strings.HasPrefix(strings.ToLower(s), "url(") {
		close := strings.IndexByte(s, ')')
		if close < 0 {
			return Paint{}, Transparent, fmt.Errorf("invalid paint %q", s)
		}
		id := strings.TrimSpace(s[4:close])
		id = strings.TrimPrefix(id, "#")
		p := Paint{Type: "gradient", Gradient: id}
		if rest := strings.TrimSpace(s[close+1:]); rest != "" {
			c, err := ParseColor(rest)
			if err == nil {
				p.Color = c
			}
		}
		return p, Transparent, nil
	}
	c, err := ParseColor(s)
	if err != nil {
		return NoPaint, Transparent, err
	}
	return Solid(c), c, nil
}

func lerpColor(a, b Color, t float64) Color {
	t = clamp01(t)
	return Color{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
		A: a.A + (b.A-a.A)*t,
	}
}

func hslToRGB(h, s, l float64) Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return Color{clamp01(r + m), clamp01(g + m), clamp01(b + m), 1}
}
