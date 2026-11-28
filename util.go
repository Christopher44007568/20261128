package main

import (
	"math"
	"strconv"
	"time"
)

func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

// ftoa formats a float with a fixed number of decimals, avoiding any
// locale-specific formatting.
func ftoa(v float64, decimals int) string {
	return strconv.FormatFloat(math.Round(v*math.Pow10(decimals))/math.Pow10(decimals),
		'f', decimals, 64)
}
