package ovarl

import (
	"fmt"
	"math"
)

// FormatSigma 把标准差格式化为 3 位有效数字的科学计数文本，例如
// "2.83e-12"。负零会被规范化成 0。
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

// FormatTau 格式化平均时间：≥ 0.001 且 < 10000 用定点，否则科学计数。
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

// FormatSlope 格式化局部斜率：保留两位小数，NaN 显示为 "—"。
func FormatSlope(s float64) string {
	if math.IsNaN(s) {
		return "—"
	}
	return fmt.Sprintf("%+.2f", s)
}

// PercentRelative 计算两个数的相对偏差百分比 |a−b|/b × 100。
// b 为 0 时若 a 也为 0 返回 0，否则返回 +Inf。
func PercentRelative(a, b float64) float64 {
	if b == 0 {
		if a == 0 {
			return 0
		}
		return math.Inf(1)
	}
	return math.Abs(a-b) / math.Abs(b) * 100.0
}

// Ratio 返回 a/b；b 为 0 时若 a 为 0 返回 1，否则返回 +Inf。
func Ratio(a, b float64) float64 {
	if b == 0 {
		if a == 0 {
			return 1
		}
		return math.Inf(1)
	}
	return a / b
}
