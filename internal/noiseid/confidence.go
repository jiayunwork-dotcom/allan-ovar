package noiseid

import (
	"fmt"

	"allan-ovar/internal/ovarl"
)

func TooShortExplanation(c *ovarl.Curve) string {
	if c == nil {
		return "曲线为空"
	}
	n := len(c.Points)
	valid := 0
	for _, p := range c.Points {
		if !isNan(p.Slope) {
			valid++
		}
	}
	return fmt.Sprintf(
		"曲线 τ 点数 %d，有效斜率 %d 个（至少需要 %d 个）：记录长度不足以识别噪声类型",
		n, valid, MinSlopePoints)
}

func NeedMorePoints() int {
	return 256
}

func SampleSizeAdvice(c *ovarl.Curve) string {
	if c == nil {
		return ""
	}
	if c.N >= NeedMorePoints() {
		return ""
	}
	return fmt.Sprintf(
		"提示：当前仅 %d 个采样点，建议延长记录到至少 %d 点再做噪声识别。",
		c.N, NeedMorePoints())
}

func isNan(v float64) bool {
	return v != v
}
