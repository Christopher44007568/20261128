package imagediff

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
)

// Golden is a multi-resolution reference image: level 0 is the native
// screenshot, each subsequent level is an area-downsampled half-resolution
// copy. Coarse levels make large-scale geometry/color drift visible while
// fine levels preserve texture and anti-aliasing detail.
type Golden struct {
	Name   string
	Levels []*image.NRGBA
	Meta   GoldenMeta
}

// GoldenMeta is persisted next to the level PNGs.
type GoldenMeta struct {
	Name       string            `json:"name"`
	BaseWidth  int               `json:"baseWidth"`
	BaseHeight int               `json:"baseHeight"`
	Levels     []GoldenLevelMeta `json:"levels"`
}

// GoldenLevelMeta describes one stored pyramid level.
type GoldenLevelMeta struct {
	Level  int    `json:"level"`
	File   string `json:"file"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// BuildPyramid constructs the mipmap chain for a base image.
func BuildPyramid(base *image.NRGBA, maxLevels, minDim int) []*image.NRGBA {
	if maxLevels <= 0 {
		maxLevels = 32
	}
	if minDim <= 0 {
		minDim = 16
	}
	levels := []*image.NRGBA{base}
	cur := base
	for len(levels) < maxLevels {
		b := cur.Bounds()
		if b.Dx()/2 < minDim || b.Dy()/2 < minDim {
			break
		}
		cur = DownsampleArea(cur)
		levels = append(levels, cur)
	}
	return levels
}

// NewGolden builds the pyramid for a reference screenshot.
func NewGolden(name string, base *image.NRGBA, maxLevels, minDim int) *Golden {
	levels := BuildPyramid(base, maxLevels, minDim)
	meta := GoldenMeta{Name: name, BaseWidth: base.Bounds().Dx(),
		BaseHeight: base.Bounds().Dy()}
	for i, lv := range levels {
		meta.Levels = append(meta.Levels, GoldenLevelMeta{
			Level: i, File: levelFileName(i),
			Width: lv.Bounds().Dx(), Height: lv.Bounds().Dy(),
		})
	}
	return &Golden{Name: name, Levels: levels, Meta: meta}
}

func levelFileName(level int) string {
	return "level" + itoa(level) + ".png"
}

// Store writes the golden into dir: one PNG per level plus golden.json.
func (g *Golden) Store(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, lv := range g.Levels {
		if err := SavePNG(filepath.Join(dir, levelFileName(i)), lv); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(g.Meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "golden.json"), data, 0o644)
}

// LoadGolden reads a stored golden pyramid back.
func LoadGolden(dir string) (*Golden, error) {
	data, err := os.ReadFile(filepath.Join(dir, "golden.json"))
	if err != nil {
		return nil, err
	}
	var meta GoldenMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, err
	}
	g := &Golden{Name: meta.Name, Meta: meta}
	for _, lm := range meta.Levels {
		img, err := LoadPNG(filepath.Join(dir, lm.File))
		if err != nil {
			return nil, err
		}
		g.Levels = append(g.Levels, img)
	}
	return g, nil
}

// BuildCurrentPyramid mirrors the golden chain so both render paths are
// measured at every shared resolution.
func BuildCurrentPyramid(base *image.NRGBA, depth, minDim int) []*image.NRGBA {
	return BuildPyramid(base, depth, minDim)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
