package ply

import (
	"math"
)

func hasRole(m Mapping, role Role) bool {
	return m.Roles[string(role)] != nil
}

func setRoleValue(vertex *Vertex, slot roleSlot, value number) {
	v := value.asFloat()
	switch slot.role {
	case RoleX:
		vertex.X = v
	case RoleY:
		vertex.Y = v
	case RoleZ:
		vertex.Z = v
	case RoleRed:
		vertex.R = colorByte(value)
	case RoleGreen:
		vertex.G = colorByte(value)
	case RoleBlue:
		vertex.B = colorByte(value)
	case RoleNormalX:
		vertex.NX = v
	case RoleNormalY:
		vertex.NY = v
	case RoleNormalZ:
		vertex.NZ = v
	case RoleConfidence:
		vertex.Confidence = normalizeConfidence(value)
	}
}

func colorByte(n number) uint8 {
	if n.typ.IsInteger() {
		maximum := n.typ.MaxUint()
		if n.typ.IsSigned() {
			maximum = signedPositiveMax(n.typ)
		}
		if maximum == 255 {
			return clampByte(n.asFloat())
		}
		if maximum > 0 {
			return clampByte(n.asFloat() * 255 / float64(maximum))
		}
		return 0
	}
	v := n.f
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v >= 0 && v <= 1 {
		return clampByte(v * 255)
	}
	return clampByte(v)
}

func normalizeConfidence(n number) float64 {
	var v float64
	if n.typ.IsInteger() {
		maximum := n.typ.MaxUint()
		if n.typ.IsSigned() {
			maximum = signedPositiveMax(n.typ)
		}
		if maximum == 0 {
			return 0
		}
		v = n.asFloat() / float64(maximum)
	} else {
		v = n.f
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Max(0, math.Min(1, v))
}

func signedPositiveMax(t DataType) uint64 {
	switch t {
	case TypeInt8:
		return math.MaxInt8
	case TypeInt16:
		return math.MaxInt16
	case TypeInt32:
		return math.MaxInt32
	case TypeInt64:
		return math.MaxInt64
	default:
		return 0
	}
}

func clampByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
