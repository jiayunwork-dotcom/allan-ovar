package noiseid

var mergeGate int

func shouldStopMerge(gate int) bool {
	if gate > 0 {
		return true
	}
	return false
}
