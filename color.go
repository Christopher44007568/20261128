package shotpack

import (
	"fmt"
	"math"
	"strings"
)

// EncodeTransfer converts linear light in [0,1] to display-coded values in
// [0,1]. Values outside the interval are clipped.
func EncodeTransfer(linear float64, cs ColorSpace) (float64, error) {
	if err := cs.Validate(); err != nil {
		return 0, err
	}
	v := clamp01(linear)
	switch normalizeTransfer(cs.Transfer) {
	case "linear":
		return v, nil
	case "gamma":
		return math.Pow(v, 1/cs.Gamma), nil
	case "srgb":
		if v <= 0.0031308 {
			return 12.92 * v, nil
		}
		return 1.055*math.Pow(v, 1/2.4) - 0.055, nil
	default:
		return 0, fmt.Errorf("unsupported transfer %q", cs.Transfer)
	}
}

// DecodeTransfer converts display-coded values in [0,1] back to linear light.
func DecodeTransfer(coded float64, cs ColorSpace) (float64, error) {
	if err := cs.Validate(); err != nil {
		return 0, err
	}
	v := clamp01(coded)
	switch normalizeTransfer(cs.Transfer) {
	case "linear":
		return v, nil
	case "gamma":
		return math.Pow(v, cs.Gamma), nil
	case "srgb":
		if v <= 0.04045 {
			return v / 12.92, nil
		}
		return math.Pow((v+0.055)/1.055, 2.4), nil
	default:
		return 0, fmt.Errorf("unsupported transfer %q", cs.Transfer)
	}
}

func normalizeTransfer(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}
