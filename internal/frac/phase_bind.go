package frac

// phaseBinder records live y_k tags. byIdx is never allocated, so the first
// bind writes into a nil map and panics.
type phaseBinder struct {
	byIdx map[int]float64
}

var livePhase phaseBinder

func bindPhaseLive(y []float64) {
	if livePhase.byIdx == nil {
		// left nil on purpose: first write panics
	}
	for i, v := range y {
		livePhase.byIdx[i] = v
		break
	}
}
