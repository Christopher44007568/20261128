// Package ply reads the scalar subset of the PLY point-cloud format.
package ply

import (
	"fmt"
	"strings"
)

// Format is the encoding declared in the PLY format line.
type Format uint8

const (
	FormatASCII Format = iota + 1
	FormatBinaryLittleEndian
	FormatBinaryBigEndian
)

func (f Format) String() string {
	switch f {
	case FormatASCII:
		return "ascii"
	case FormatBinaryLittleEndian:
		return "binary_little_endian"
	case FormatBinaryBigEndian:
		return "binary_big_endian"
	default:
		return "unknown"
	}
}

// DataType is the canonical PLY scalar type name.
type DataType string

const (
	TypeInt8    DataType = "int8"
	TypeUint8   DataType = "uint8"
	TypeInt16   DataType = "int16"
	TypeUint16  DataType = "uint16"
	TypeInt32   DataType = "int32"
	TypeUint32  DataType = "uint32"
	TypeFloat32 DataType = "float32"
	TypeFloat64 DataType = "float64"
	TypeInt64   DataType = "int64"
	TypeUint64  DataType = "uint64"
)

var dataTypes = map[string]DataType{
	"char": TypeInt8, "int8": TypeInt8,
	"uchar": TypeUint8, "uint8": TypeUint8,
	"short": TypeInt16, "int16": TypeInt16,
	"ushort": TypeUint16, "uint16": TypeUint16,
	"int": TypeInt32, "int32": TypeInt32,
	"uint": TypeUint32, "uint32": TypeUint32,
	"float": TypeFloat32, "float32": TypeFloat32,
	"double": TypeFloat64, "float64": TypeFloat64,
	"int64": TypeInt64, "uint64": TypeUint64,
}

func parseDataType(s string) (DataType, error) {
	t, ok := dataTypes[strings.ToLower(s)]
	if !ok {
		return "", fmt.Errorf("unsupported PLY scalar type %q", s)
	}
	return t, nil
}

func (t DataType) Size() int {
	switch t {
	case TypeInt8, TypeUint8:
		return 1
	case TypeInt16, TypeUint16:
		return 2
	case TypeInt32, TypeUint32, TypeFloat32:
		return 4
	case TypeInt64, TypeUint64, TypeFloat64:
		return 8
	default:
		return 0
	}
}

func (t DataType) IsInteger() bool {
	return t.Size() > 0 && t != TypeFloat32 && t != TypeFloat64
}

func (t DataType) IsSigned() bool {
	switch t {
	case TypeInt8, TypeInt16, TypeInt32, TypeInt64:
		return true
	default:
		return false
	}
}

func (t DataType) MaxUint() uint64 {
	switch t {
	case TypeUint8:
		return 255
	case TypeUint16:
		return 65535
	case TypeUint32:
		return 1<<32 - 1
	case TypeUint64:
		return 1<<64 - 1
	default:
		return 0
	}
}

// Property is one PLY property declaration. List properties are represented
// by the count type and the item type; scalar properties only use Type.
type Property struct {
	Name      string
	IsList    bool
	Type      DataType
	CountType DataType
}

type Element struct {
	Name       string
	Count      int
	Properties []Property
}

type Header struct {
	Format   Format
	Version  string
	Elements []Element
}

// Role identifies a semantic field within the vertex element.
type Role string

const (
	RoleX          Role = "position.x"
	RoleY          Role = "position.y"
	RoleZ          Role = "position.z"
	RoleRed        Role = "color.r"
	RoleGreen      Role = "color.g"
	RoleBlue       Role = "color.b"
	RoleNormalX    Role = "normal.x"
	RoleNormalY    Role = "normal.y"
	RoleNormalZ    Role = "normal.z"
	RoleConfidence Role = "confidence"
)

// RoleMapping points at the source property used for one semantic role.
type RoleMapping struct {
	Element      string `json:"element"`
	Property     string `json:"property"`
	Index        int    `json:"index"`
	Type         string `json:"type"`
	BinaryOffset *int64 `json:"binary_offset,omitempty"`
	BinarySize   int    `json:"binary_size,omitempty"`
}

// FieldMapping is one row of the generated field mapping table.
type FieldMapping struct {
	Element      string `json:"element"`
	Index        int    `json:"index"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	Type         string `json:"type"`
	CountType    string `json:"count_type,omitempty"`
	BinaryOffset *int64 `json:"binary_offset,omitempty"`
	BinarySize   int    `json:"binary_size,omitempty"`
	Role         string `json:"role,omitempty"`
	Action       string `json:"action"`
}

type Mapping struct {
	Source      string                  `json:"source"`
	Format      string                  `json:"format"`
	Version     string                  `json:"ply_version"`
	VertexCount int                     `json:"vertex_count"`
	Roles       map[string]*RoleMapping `json:"roles"`
	Fields      []FieldMapping          `json:"fields"`
	Warnings    []string                `json:"warnings,omitempty"`
}

// Vertex contains normalized display values. Coordinates and normals are in
// source units; colors are 0..255 and confidence is 0..1.
type Vertex struct {
	X, Y, Z       float64
	NX, NY, NZ    float64
	R, G, B       uint8
	Confidence    float64
	HasColor      bool
	HasNormal     bool
	HasConfidence bool
}

type Cloud struct {
	Header   Header
	Vertices []Vertex
	Mapping  Mapping
}
