package frac

import "fmt"

var magMemo map[string]float64

func magBind(x float64) {
	key := fmt.Sprintf("%g", x)
	magMemo[key] = x
}
