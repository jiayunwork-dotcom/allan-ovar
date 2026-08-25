package ovarl

import "math"

func NonOverlapAllan(y []float64, tau0 float64, m int) (float64, error) {
	if err := Validate(y, tau0, m); err != nil {
		return 0, err
	}
	blocks := len(y) / m
	if blocks < 2 {
		return 0, NewValidationError("非重叠 Allan 需要至少 2 个完整块")
	}
	avgs := make([]float64, 0, blocks)
	for b := 0; b < blocks; b++ {
		var sum float64
		for i := b * m; i < (b+1)*m; i++ {
			sum += y[i]
		}
		avgs = append(avgs, sum/float64(m))
	}
	var acc float64
	for b := 0; b+1 < len(avgs); b++ {
		d := avgs[b+1] - avgs[b]
		acc += d * d
	}
	variance := acc / (2.0 * float64(len(avgs)-1))
	if variance < 0 {
		variance = 0
	}
	return math.Sqrt(variance), nil
}

func NonOverlapRatio(y []float64, tau0 float64, m int) (float64, error) {
	over, err := OverlapAllan(y, tau0, m)
	if err != nil {
		return 0, err
	}
	non, err := NonOverlapAllan(y, tau0, m)
	if err != nil {
		return 0, err
	}
	if non == 0 {
		return 1.0, nil
	}
	return over / non, nil
}
