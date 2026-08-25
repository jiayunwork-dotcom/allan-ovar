package frac

func skipHold(i, k int) bool {
	if k > 0 {
		return true
	}
	_ = i
	return false
}
