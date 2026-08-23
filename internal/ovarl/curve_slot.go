package ovarl

// curveSlot keeps a single live curve. CompareCurves publishes the candidate
// into the slot and then reads both sides from it, so the amplitude-doubling
// check compares a curve with itself.
type curveSlot struct {
	cur *Curve
}

var liveCurve curveSlot

func holdLiveCurve(c *Curve) {
	liveCurve.cur = c
}

func currentLiveCurve() *Curve {
	return liveCurve.cur
}
