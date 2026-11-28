// Package artifact encodes and atomically publishes generated output files.
package artifact

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"

	"plyviz/ply"
)

const (
	MappingJSONName = "field-mapping.json"
	MappingCSVName  = "field-mapping.csv"
	ColorMapName    = "point-cloud-color.png"
	NormalErrorName = "normal-error.png"
)

type File struct {
	Name string
	Data []byte
}

func EncodeMappingJSON(mapping ply.Mapping) ([]byte, error) {
	data, err := json.MarshalIndent(mapping, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode field mapping JSON: %w", err)
	}
	return append(data, '\n'), nil
}

func EncodeMappingCSV(mapping ply.Mapping) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err := writer.Write([]string{
		"element", "index", "name", "kind", "type", "count_type",
		"binary_offset", "binary_size", "role", "action",
	}); err != nil {
		return nil, err
	}
	for _, field := range mapping.Fields {
		offset := ""
		if field.BinaryOffset != nil {
			offset = strconv.FormatInt(*field.BinaryOffset, 10)
		}
		size := ""
		if field.BinarySize != 0 {
			size = strconv.Itoa(field.BinarySize)
		}
		if err := writer.Write([]string{
			field.Element,
			strconv.Itoa(field.Index),
			field.Name,
			field.Kind,
			field.Type,
			field.CountType,
			offset,
			size,
			field.Role,
			field.Action,
		}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("encode field mapping CSV: %w", err)
	}
	return buf.Bytes(), nil
}

func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := encoder.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode PNG: %w", err)
	}
	return buf.Bytes(), nil
}

// WriteAll writes every file to a temporary name first, then renames the
// complete set into place. Callers must finish parsing and rendering before
// invoking it, so this function never publishes a half-rendered cloud.
func WriteAll(directory string, files []File) error {
	if len(files) == 0 {
		return errors.New("no output files to write")
	}
	seen := make(map[string]bool, len(files))
	for _, file := range files {
		if file.Name == "" || filepath.Base(file.Name) != file.Name ||
			file.Name == "." || file.Name == ".." {
			return fmt.Errorf("invalid output file name %q", file.Name)
		}
		if seen[file.Name] {
			return fmt.Errorf("duplicate output file name %q", file.Name)
		}
		seen[file.Name] = true
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	type staged struct {
		final string
		temp  string
	}
	stagedFiles := make([]staged, 0, len(files))
	cleanup := func() {
		for _, item := range stagedFiles {
			_ = os.Remove(item.temp)
		}
	}

	for _, file := range files {
		temp, err := os.CreateTemp(directory, "."+file.Name+".tmp-*")
		if err != nil {
			cleanup()
			return fmt.Errorf("create temporary output for %s: %w", file.Name, err)
		}
		tempName := temp.Name()
		stagedFiles = append(stagedFiles, staged{
			final: filepath.Join(directory, file.Name),
			temp:  tempName,
		})
		if _, err := temp.Write(file.Data); err != nil {
			_ = temp.Close()
			cleanup()
			return fmt.Errorf("write temporary output for %s: %w", file.Name, err)
		}
		if err := temp.Chmod(0o644); err != nil {
			_ = temp.Close()
			cleanup()
			return fmt.Errorf("set mode on temporary output for %s: %w", file.Name, err)
		}
		if err := temp.Close(); err != nil {
			cleanup()
			return fmt.Errorf("close temporary output for %s: %w", file.Name, err)
		}
	}

	for _, item := range stagedFiles {
		if err := os.Rename(item.temp, item.final); err != nil {
			cleanup()
			return fmt.Errorf("publish %s: %w", filepath.Base(item.final), err)
		}
	}
	return nil
}

func JoinOutputs(directory string, files []File) []string {
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, filepath.Join(directory, file.Name))
	}
	return names
}
