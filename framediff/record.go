package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
)

// FrameRecord captures everything needed to audit a rendered frame:
// camera, instances, materials, draw order and the pixel hash.
type FrameRecord struct {
	Width     int          `json:"width"`
	Height    int          `json:"height"`
	Seed      int64        `json:"seed"`
	SceneHash string       `json:"scene_hash"`
	PixelHash string       `json:"pixel_hash"`
	Camera    Camera       `json:"camera"`
	LightDir  Vec3         `json:"light_dir"`
	Materials []Material   `json:"materials"`
	Instances []Instance   `json:"instances"`
	DrawOrder []DrawRecord `json:"draw_order"`
}

func PixelHash(pix []byte) string {
	sum := sha256.Sum256(pix)
	return hex.EncodeToString(sum[:])
}

func SceneHash(scene *Scene) string {
	// json.Marshal sorts map keys and preserves struct field order,
	// so the encoding is stable for identical scenes.
	data, err := json.Marshal(scene)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func NewRecord(scene *Scene, frame *Frame) *FrameRecord {
	return &FrameRecord{
		Width:     frame.Width,
		Height:    frame.Height,
		Seed:      scene.Seed,
		SceneHash: SceneHash(scene),
		PixelHash: PixelHash(frame.Img.Pix),
		Camera:    scene.Camera,
		LightDir:  scene.LightDir,
		Materials: scene.Materials,
		Instances: scene.Instances,
		DrawOrder: frame.DrawOrder,
	}
}

// RunDir groups the artifacts of one render run.
type RunDir struct {
	Record   *FrameRecord
	Coverage []int32
	Pixels   []byte // RGBA
}

func SaveRun(dir string, scene *Scene, frame *Frame) (*FrameRecord, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	rec := NewRecord(scene, frame)

	imgFile, err := os.Create(filepath.Join(dir, "frame.png"))
	if err != nil {
		return nil, err
	}
	defer imgFile.Close()
	if err := png.Encode(imgFile, frame.Img); err != nil {
		return nil, err
	}

	recData, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "record.json"), recData, 0o644); err != nil {
		return nil, err
	}

	covData := make([]byte, len(frame.Coverage)*4)
	for i, v := range frame.Coverage {
		binary.LittleEndian.PutUint32(covData[i*4:], uint32(v))
	}
	if err := os.WriteFile(filepath.Join(dir, "coverage.bin"), covData, 0o644); err != nil {
		return nil, err
	}
	return rec, nil
}

func LoadRun(dir string) (*RunDir, error) {
	recData, err := os.ReadFile(filepath.Join(dir, "record.json"))
	if err != nil {
		return nil, err
	}
	var rec FrameRecord
	if err := json.Unmarshal(recData, &rec); err != nil {
		return nil, fmt.Errorf("parse record: %w", err)
	}

	imgFile, err := os.Open(filepath.Join(dir, "frame.png"))
	if err != nil {
		return nil, err
	}
	defer imgFile.Close()
	img, err := png.Decode(imgFile)
	if err != nil {
		return nil, err
	}
	bounds := img.Bounds()
	if bounds.Dx() != rec.Width || bounds.Dy() != rec.Height {
		return nil, fmt.Errorf("frame.png size %dx%d does not match record %dx%d",
			bounds.Dx(), bounds.Dy(), rec.Width, rec.Height)
	}
	pixels := make([]byte, rec.Width*rec.Height*4)
	for y := 0; y < rec.Height; y++ {
		for x := 0; x < rec.Width; x++ {
			r, g, b, a := img.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			off := (y*rec.Width + x) * 4
			pixels[off+0] = byte(r >> 8)
			pixels[off+1] = byte(g >> 8)
			pixels[off+2] = byte(b >> 8)
			pixels[off+3] = byte(a >> 8)
		}
	}
	if got := PixelHash(pixels); got != rec.PixelHash {
		return nil, fmt.Errorf("pixel hash mismatch: record %s, frame.png %s", rec.PixelHash, got)
	}

	covData, err := os.ReadFile(filepath.Join(dir, "coverage.bin"))
	if err != nil {
		return nil, err
	}
	if len(covData) != rec.Width*rec.Height*4 {
		return nil, fmt.Errorf("coverage.bin size %d, want %d", len(covData), rec.Width*rec.Height*4)
	}
	coverage := make([]int32, rec.Width*rec.Height)
	for i := range coverage {
		coverage[i] = int32(binary.LittleEndian.Uint32(covData[i*4:]))
	}
	return &RunDir{Record: &rec, Coverage: coverage, Pixels: pixels}, nil
}
