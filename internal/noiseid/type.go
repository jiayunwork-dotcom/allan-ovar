// Package noiseid 在 log τ–log σ 平面上识别时频噪声类型。
//
// 重叠 Allan 曲线 σ_y(τ) 的局部斜率对应不同噪声过程：
//
//	斜率约 −1     → 白相位噪声（white phase modulation）
//	斜率约 −1/2   → 白频率噪声（white frequency modulation）
//	斜率约 +1/2   → 随机游走频率（random walk frequency modulation）
//
// 分类使用钉死的斜率区间，落在区间之间的过渡值一律标 Unknown，绝不硬贴
// 一种类型。记录太短（斜率点不足）时同样返回 Unknown。全零序列整条曲线
// σ_y = 0，标 AllZero。
package noiseid

import "fmt"

// NoiseType 是识别出的噪声类型。零值是 Unknown。
type NoiseType int

const (
	// Unknown 表示斜率不在任何钉死区间内，或记录太短无法判断。
	Unknown NoiseType = iota
	// WhitePhase 是白相位噪声，理想斜率 −1。
	WhitePhase
	// WhiteFreq 是白频率噪声，理想斜率 −1/2。
	WhiteFreq
	// RandomWalk 是随机游走频率噪声，理想斜率 +1/2。
	RandomWalk
	// AllZero 表示整条采样序列全为零，σ_y 恒为 0。
	AllZero
)

// String 返回英文标识，用于机器可读输出。
func (t NoiseType) String() string {
	switch t {
	case WhitePhase:
		return "white-phase"
	case WhiteFreq:
		return "white-freq"
	case RandomWalk:
		return "random-walk"
	case AllZero:
		return "all-zero"
	default:
		return "unknown"
	}
}

// ChineseName 返回中文名称，用于人类可读的表格。
func (t NoiseType) ChineseName() string {
	switch t {
	case WhitePhase:
		return "白相位"
	case WhiteFreq:
		return "白频率"
	case RandomWalk:
		return "随机游走"
	case AllZero:
		return "全零"
	default:
		return "未知"
	}
}

// IdealSlope 返回该类噪声的理想 log–log 斜率文本；Unknown/AllZero 返回 "—"。
func (t NoiseType) IdealSlope() string {
	switch t {
	case WhitePhase:
		return "-1"
	case WhiteFreq:
		return "-1/2"
	case RandomWalk:
		return "+1/2"
	default:
		return "—"
	}
}

// Describe 返回一行完整描述，例如 "白频率噪声（斜率约 -1/2）"。
func (t NoiseType) Describe() string {
	if t == Unknown {
		return "未知（记录太短或斜率未落入钉死区间）"
	}
	if t == AllZero {
		return "全零序列，σ_y = 0"
	}
	return fmt.Sprintf("%s噪声（斜率约 %s）", t.ChineseName(), t.IdealSlope())
}
