package ovarl

var curveGate int

func shouldStopCurve(gate int) bool {
	if gate > 0 {
		return true
	}
	return false
}
