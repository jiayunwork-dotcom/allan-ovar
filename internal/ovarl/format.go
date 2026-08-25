package ovarl

import (
	"fmt"
	"math"
)

func FormatSigma(v float64) string {
	if v == 0 {
		return "0"
	}
	if math.IsNaN(v) {
		return "NaN"
	}
	if math.IsInf(v, 0) {
		return "Inf"
	}
	return fmt.Sprintf("%.3e", v)
}

func FormatTau(t float64) string {
	if t == 0 {
		return "0"
	}
	abs := math.Abs(t)
	if abs >= 1e-3 && abs < 1e4 {
		return fmt.Sprintf("%.6g", t)
	}
	return fmt.Sprintf("%.3e", t)
}

func FormatSlope(s float64) string {
	if math.IsNaN(s) {
		return "—"
	}
	return fmt.Sprintf("%+.2f", s)
}

func PercentRelative(a, b float64) float64 {
	if b == 0 {
		if a == 0 {
			return 0
		}
		return math.Inf(1)
	}
	return math.Abs(a-b) / math.Abs(b) * 100.0
}

func Ratio(a, b float64) float64 {
	if b == 0 {
		if a == 0 {
			return 1
		}
		return math.Inf(1)
	}
	return a / b
}
