package noiseid

import "math"

func ClassifySlope(s float64) NoiseType {
	if math.IsNaN(s) {
		return Unknown
	}
	switch {
	case s >= WhitePhaseSlopeMin && s < WhitePhaseSlopeMax:
		return WhitePhase
	case s >= WhiteFreqSlopeMin && s < WhiteFreqSlopeMax:
		return WhiteFreq
	case s >= RandomWalkSlopeMin && s <= RandomWalkSlopeMax:
		return RandomWalk
	default:
		return Unknown
	}
}

type SlopeClass struct {
	Slope float64
	Type  NoiseType
	Valid bool
}

func ClassifySlopes(slopes []float64) []SlopeClass {
	out := make([]SlopeClass, len(slopes))
	for i, s := range slopes {
		out[i] = SlopeClass{Slope: s, Type: ClassifySlope(s), Valid: !math.IsNaN(s)}
	}
	return out
}

func SlopeFromLogs(logTau1, logSigma1, logTau2, logSigma2 float64) float64 {
	dt := logTau2 - logTau1
	if dt == 0 {
		return math.NaN()
	}
	return (logSigma2 - logSigma1) / dt
}

func Log10(v float64) float64 {
	return math.Log10(v)
}
