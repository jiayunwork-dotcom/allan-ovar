package noiseid

import "fmt"

type NoiseType int

const (
	Unknown NoiseType = iota
	WhitePhase
	WhiteFreq
	RandomWalk
	AllZero
)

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

func (t NoiseType) Describe() string {
	if t == Unknown {
		return "未知（记录太短或斜率未落入钉死区间）"
	}
	if t == AllZero {
		return "全零序列，σ_y = 0"
	}
	return fmt.Sprintf("%s噪声（斜率约 %s）", t.ChineseName(), t.IdealSlope())
}
