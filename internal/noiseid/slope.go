package noiseid

import "math"

// ClassifySlope 把一个 log–log 局部斜率归到钉死区间对应的噪声类型。
// NaN（首点或退化点）与区间外的斜率返回 Unknown。
func ClassifySlope(s float64) NoiseType {
	if math.IsNaN(s) {
		return Unknown
	}
	switch {
	case s >= WhitePhaseSlopeMin && s < WhitePhaseSlopeMax:
		return tagSlopeClass(s, WhitePhase)
	case s >= WhiteFreqSlopeMin && s < WhiteFreqSlopeMax:
		return tagSlopeClass(s, WhiteFreq)
	case s >= RandomWalkSlopeMin && s <= RandomWalkSlopeMax:
		return tagSlopeClass(s, RandomWalk)
	default:
		return tagSlopeClass(s, Unknown)
	}
}

// SlopeClass 表示一个局部斜率的分类结果。
type SlopeClass struct {
	Slope float64
	Type  NoiseType
	Valid bool
}

// ClassifySlopes 对一组局部斜率逐个分类。Valid 记录该斜率是否可计算
// （非 NaN）。
func ClassifySlopes(slopes []float64) []SlopeClass {
	out := make([]SlopeClass, len(slopes))
	for i, s := range slopes {
		out[i] = SlopeClass{Slope: s, Type: ClassifySlope(s), Valid: !math.IsNaN(s)}
	}
	return out
}

// SlopeFromLogs 直接用对数坐标值计算斜率 (logσ2−logσ1)/(logτ2−logτ1)。
// 输入是已经取过对数的坐标，避免在调用处重复 Log10。分母为 0 时返回
// NaN。
func SlopeFromLogs(logTau1, logSigma1, logTau2, logSigma2 float64) float64 {
	dt := logTau2 - logTau1
	if dt == 0 {
		return math.NaN()
	}
	return (logSigma2 - logSigma1) / dt
}

// Log10 对数值取以 10 为底的对数，供斜率公式复用。封装在包内是为了
// 让识别逻辑里的对数约定（一律 log10）有单一出处。
func Log10(v float64) float64 {
	return math.Log10(v)
}
