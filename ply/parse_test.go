package ply

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

func TestBinaryFieldsMapByNameNotOrder(t *testing.T) {
	const header = `ply
format binary_little_endian 1.0
element vertex 2
property float x
property float confidence
property uchar blue
property float z
property float nx
property uchar red
property float y
property float ny
property float nz
property uchar green
property float unknown_scalar
property list uchar int unknown_list
element face 1
property list uchar int vertex_indices
end_header
`
	var data bytes.Buffer
	data.WriteString(header)
	for i, c := range []struct {
		x, z, y    float32
		nx, ny, nz float32
		r, g, b    uint8
		confidence float32
	}{
		{1, 3, 2, 0, 0, 1, 200, 100, 30, 0.25},
		{4, 6, 5, 1, 0, 0, 10, 20, 240, 0.75},
	} {
		writeF32(&data, c.x)
		writeF32(&data, c.confidence)
		data.WriteByte(c.b)
		writeF32(&data, c.z)
		writeF32(&data, c.nx)
		data.WriteByte(c.r)
		writeF32(&data, c.y)
		writeF32(&data, c.ny)
		writeF32(&data, c.nz)
		data.WriteByte(c.g)
		writeF32(&data, float32(100+i))
		data.WriteByte(2)
		writeI32(&data, 7)
		writeI32(&data, 8)
	}
	data.WriteByte(3)
	writeI32(&data, 0)
	writeI32(&data, 1)
	writeI32(&data, 2)

	cloud, err := Decode(&data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if len(cloud.Vertices) != 2 {
		t.Fatalf("vertices = %d, want 2", len(cloud.Vertices))
	}
	first := cloud.Vertices[0]
	if first.X != 1 || first.Y != 2 || first.Z != 3 {
		t.Errorf("position = (%v,%v,%v), want (1,2,3)", first.X, first.Y, first.Z)
	}
	if first.R != 200 || first.G != 100 || first.B != 30 {
		t.Errorf("color = (%d,%d,%d), want (200,100,30)", first.R, first.G, first.B)
	}
	if first.NX != 0 || first.NY != 0 || first.NZ != 1 {
		t.Errorf("normal = (%v,%v,%v), want (0,0,1)", first.NX, first.NY, first.NZ)
	}
	if math.Abs(first.Confidence-0.25) > 1e-6 {
		t.Errorf("confidence = %v, want 0.25", first.Confidence)
	}
	if !first.HasColor || !first.HasNormal || !first.HasConfidence {
		t.Errorf("field group flags not set: %+v", first)
	}
	if got := cloud.Mapping.Roles[string(RoleBlue)].Property; got != "blue" {
		t.Errorf("blue mapped to %q", got)
	}
	if got := *cloud.Mapping.Roles[string(RoleX)].BinaryOffset; got != 0 {
		t.Errorf("x offset = %d, want 0", got)
	}
	if got := *cloud.Mapping.Roles[string(RoleRed)].BinaryOffset; got != 17 {
		t.Errorf("red offset = %d, want 17", got)
	}
}

func TestASCIIUnknownFieldsAndTrailingData(t *testing.T) {
	const data = `ply
format ascii 1.0
comment field order is deliberately unusual
element vertex 1
property float z
property uchar green
property float x
property uchar blue
property float nx
property float y
property float ny
property uchar red
property float nz
property float confidence
property int unused
property list uchar float padding
element face 1
property list uchar int vertex_indices
end_header
9 33 1 44 0 2 0 55 1 0.5 -7 2 1.5 2.5 3 0 1 2
`
	cloud, err := Decode(strings.NewReader(data))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	v := cloud.Vertices[0]
	if v.X != 1 || v.Y != 2 || v.Z != 9 {
		t.Errorf("position = (%v,%v,%v), want (1,2,9)", v.X, v.Y, v.Z)
	}
	if v.R != 55 || v.G != 33 || v.B != 44 {
		t.Errorf("color = (%d,%d,%d), want (55,33,44)", v.R, v.G, v.B)
	}
	if v.NX != 0 || v.NY != 0 || v.NZ != 1 || v.Confidence != 0.5 {
		t.Errorf("normal/confidence = (%v,%v,%v,%v)", v.NX, v.NY, v.NZ, v.Confidence)
	}

	extra := data + "99\n"
	if _, err := Decode(strings.NewReader(extra)); err == nil ||
		!strings.Contains(err.Error(), "trailing") {
		t.Fatalf("extra token error = %v, want trailing-data error", err)
	}
}

func TestBigEndianBinary(t *testing.T) {
	const header = `ply
format binary_big_endian 1.0
element vertex 1
property double x
property double y
property double z
end_header
`
	var data bytes.Buffer
	data.WriteString(header)
	for _, v := range []float64{1.5, -2.5, 3.25} {
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], math.Float64bits(v))
		data.Write(buf[:])
	}
	cloud, err := Decode(&data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	v := cloud.Vertices[0]
	if v.X != 1.5 || v.Y != -2.5 || v.Z != 3.25 {
		t.Errorf("position = (%v,%v,%v)", v.X, v.Y, v.Z)
	}
}

func TestUnknownBinaryListBeforeMappedFields(t *testing.T) {
	const header = `ply
format binary_little_endian 1.0
element vertex 1
property uchar red
property list uchar float mystery
property float x
property uchar green
property float y
property uchar blue
property float z
property float nx
property float ny
property float nz
property float confidence
end_header
`
	var data bytes.Buffer
	data.WriteString(header)
	data.WriteByte(10)
	data.WriteByte(2)
	writeF32(&data, 1.5)
	writeF32(&data, 2.5)
	writeF32(&data, 1)
	data.WriteByte(20)
	writeF32(&data, 2)
	data.WriteByte(30)
	writeF32(&data, 3)
	writeF32(&data, 0)
	writeF32(&data, 0)
	writeF32(&data, 1)
	writeF32(&data, 0.75)

	cloud, err := Decode(&data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	v := cloud.Vertices[0]
	if v.X != 1 || v.Y != 2 || v.Z != 3 {
		t.Errorf("position = (%v,%v,%v), want (1,2,3)", v.X, v.Y, v.Z)
	}
	if v.R != 10 || v.G != 20 || v.B != 30 {
		t.Errorf("color = (%d,%d,%d), want (10,20,30)", v.R, v.G, v.B)
	}
	if v.NX != 0 || v.NY != 0 || v.NZ != 1 || v.Confidence != 0.75 {
		t.Errorf("normal/confidence = (%v,%v,%v,%v)", v.NX, v.NY, v.NZ, v.Confidence)
	}
	mystery := cloud.Mapping.Fields[1]
	if mystery.Action != "skipped" || mystery.Kind != "list" {
		t.Errorf("unknown list mapping = %+v", mystery)
	}
	if cloud.Mapping.Roles[string(RoleX)].Property != "x" {
		t.Errorf("x mapping = %+v", cloud.Mapping.Roles[string(RoleX)])
	}
}

func TestTruncatedDataIsRejected(t *testing.T) {
	const ascii = `ply
format ascii 1.0
element vertex 2
property float x
property float y
property float z
end_header
0 0 0
1 2
`
	if _, err := Decode(strings.NewReader(ascii)); err == nil ||
		!strings.Contains(err.Error(), "truncated") {
		t.Fatalf("ASCII truncation error = %v", err)
	}

	const binaryHeader = `ply
format binary_little_endian 1.0
element vertex 2
property float x
property float y
property float z
element face 1
property list uchar int vertex_indices
end_header
`
	var data bytes.Buffer
	data.WriteString(binaryHeader)
	for i := 0; i < 6; i++ {
		writeF32(&data, float32(i))
	}
	data.WriteByte(3)
	writeI32(&data, 0)
	writeI32(&data, 1)
	if _, err := Decode(&data); err == nil || !strings.Contains(err.Error(), "truncated") {
		t.Fatalf("binary truncation error = %v", err)
	}
}

func TestDuplicateSemanticRoleIsRejected(t *testing.T) {
	const data = `ply
format ascii 1.0
element vertex 1
property float x
property float y
property float z
property uchar red
property uchar r
end_header
0 0 0 1 2
`
	if _, err := Decode(strings.NewReader(data)); err == nil ||
		!strings.Contains(err.Error(), "both map to role") {
		t.Fatalf("duplicate role error = %v", err)
	}
}

func writeF32(w *bytes.Buffer, v float32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], math.Float32bits(v))
	w.Write(buf[:])
}

func writeI32(w *bytes.Buffer, v int32) {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], uint32(v))
	w.Write(buf[:])
}
