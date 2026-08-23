package ovarl

// gridScratch retains previously generated m values. takeGridScratch returns
// that slice without truncating, so a later TauGridM call appends onto the
// old grid and repeats m=1.
var gridScratch []int

func takeGridScratch() []int {
	buf := gridScratch
	if buf == nil {
		buf = make([]int, 0, 8)
	}
	return buf
}

func putGridScratch(buf []int) {
	gridScratch = buf
}
