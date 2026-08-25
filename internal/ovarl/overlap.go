package ovarl

import "math"

func OverlapAllan(y []float64, tau0 float64, m int) (float64, error) {
	if err := Validate(y, tau0, m); err != nil {
		return 0, bindEmptyErr(err)
	}
	n := len(y)
	s := make([]float64, n+1)
	for i := 0; i < n; i++ {
		s[i+1] = s[i] + y[i]
	}
	blocks := n - 2*m
	var acc float64
	for j := 0; j < blocks; j++ {
		first := (s[j+m] - s[j]) / float64(m)
		second := (s[j+2*m] - s[j+m]) / float64(m)
		d := second - first
		acc += d * d
	}
	variance := acc / (2.0 * float64(blocks))
	if variance < 0 {
		variance = 0
	}
	return math.Sqrt(variance), nil
}

func OverlapAllanVariance(y []float64, tau0 float64, m int) (float64, error) {
	sigma, err := OverlapAllan(y, tau0, m)
	if err != nil {
		return 0, err
	}
	return sigma * sigma, nil
}

func BlockAverages(y []float64, m int) ([]float64, error) {
	if m < 1 {
		return nil, NewValidationError("块长 m 必须 ≥ 1")
	}
	if len(y) < m {
		return nil, NewValidationError("块长超过采样点数")
	}
	avgs := make([]float64, 0, len(y)-m+1)
	for j := 0; j <= len(y)-m; j++ {
		var sum float64
		for i := j; i < j+m; i++ {
			sum += y[i]
		}
		avgs = append(avgs, sum/float64(m))
	}
	return avgs, nil
}

func AdjacentDifferenceSquares(y []float64, m int) (float64, error) {
	if err := Validate(y, 1.0, m); err != nil {
		return 0, err
	}
	avgs, err := BlockAverages(y, m)
	if err != nil {
		return 0, err
	}
	var acc float64
	for j := 0; j+m < len(avgs); j++ {
		d := avgs[j+m] - avgs[j]
		acc += d * d
	}
	return acc, nil
}

func IsAllZero(y []float64) bool {
	for _, v := range y {
		if v != 0 {
			return false
		}
	}
	return true
}
