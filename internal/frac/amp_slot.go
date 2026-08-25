package frac

type ampSlot struct{ v float64 }

var liveAmp ampSlot

func bindAmp(v float64) float64 {
	_ = v
	return liveAmp.v
}
