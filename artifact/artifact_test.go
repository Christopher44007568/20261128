package artifact

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plyviz/ply"
)

func TestWriteAllPublishesFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "out")
	files := []File{
		{Name: "a.txt", Data: []byte("alpha")},
		{Name: "b.txt", Data: []byte("beta")},
	}
	if err := WriteAll(dir, files); err != nil {
		t.Fatalf("WriteAll: %v", err)
	}
	for _, want := range files {
		got, err := os.ReadFile(filepath.Join(dir, want.Name))
		if err != nil {
			t.Fatalf("read %s: %v", want.Name, err)
		}
		if !bytes.Equal(got, want.Data) {
			t.Errorf("%s = %q, want %q", want.Name, got, want.Data)
		}
	}
	matches, err := filepath.Glob(filepath.Join(dir, ".*.tmp-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 0 {
		t.Errorf("temporary files were left behind: %v", matches)
	}
}

func TestEncodeMappingCSVHasAllFields(t *testing.T) {
	mapping := ply.Mapping{
		Fields: []ply.FieldMapping{
			{Element: "vertex", Index: 0, Name: "x", Kind: "scalar", Type: "float32", Action: "mapped", Role: "position.x"},
			{Element: "vertex", Index: 1, Name: "mystery", Kind: "list", Type: "int32", CountType: "uint8", Action: "skipped"},
		},
	}
	data, err := EncodeMappingCSV(mapping)
	if err != nil {
		t.Fatalf("EncodeMappingCSV: %v", err)
	}
	text := string(data)
	for _, want := range []string{"position.x", "mystery", "list", "uint8", "skipped"} {
		if !strings.Contains(text, want) {
			t.Errorf("CSV does not contain %q:\n%s", want, text)
		}
	}
}

func TestWriteAllRejectsPathTraversal(t *testing.T) {
	err := WriteAll(t.TempDir(), []File{{Name: "../escape.txt", Data: []byte("x")}})
	if err == nil {
		t.Fatal("WriteAll accepted a path traversal name")
	}
}
