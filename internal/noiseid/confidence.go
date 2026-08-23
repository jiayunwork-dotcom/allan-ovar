package noiseid

import (
	"fmt"

	"allan-ovar/internal/ovarl"
)

// TooShortExplanation 返回记录太短的具体原因文本。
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

// NeedMorePoints 返回为识别到指定噪声类型建议的记录长度（采样点数）。
// 经验规则：每种类型至少需要其斜率区间对应的 3 个 decade，即点数
// 大约 1000·m_min。这里给出保守下界 N ≥ 256，供 CLI 提示用。
func NeedMorePoints() int {
	return 256
}

// SampleSizeAdvice 生成记录长度建议文本。曲线点数明显不足时提醒用户
// 延长观测，而不是硬贴噪声类型。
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
