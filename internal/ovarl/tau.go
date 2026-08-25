package ovarl

import (
	"fmt"
	"math"
	"sort"
)

type TauGridOptions struct {
	PointsPerDecade int
}

func DefaultTauGridOptions() TauGridOptions {
	return TauGridOptions{PointsPerDecade: 8}
}

func MaxTauM(n int) int {
	if n < 0 {
		return 0
	}
	return n / 3
}

func RecordLength(n int, tau0 float64) float64 {
	return float64(n) * tau0
}

func TauGridM(n, pointsPerDecade int) ([]int, error) {
	if n < MinPoints {
		return nil, NewValidationError(fmt.Sprintf(
			"点数太少：需要至少 %d 个采样点，实际 %d 个", MinPoints, n))
	}
	pts := pointsPerDecade
	if pts <= 0 {
		pts = 8
	}
	mMax := MaxTauM(n)
	if mMax < 1 {
		return nil, NewValidationError("块长上限为 0，无法生成 τ 网格")
	}
	seen := map[int]bool{}
	out := make([]int, 0, mMax+1)
	lo := math.Log10(1.0)
	hi := math.Log10(float64(mMax))
	steps := int(math.Ceil((hi - lo) * float64(pts)))
	for i := 0; i <= steps; i++ {
		t := lo + float64(i)/float64(pts)
		if t > hi+1e-9 {
			t = hi
		}
		m := int(math.Round(math.Pow(10, t)))
		if m < 1 {
			m = 1
		}
		if m > mMax {
			m = mMax
		}
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	if !seen[1] {
		out = append(out, 1)
	}
	if n >= 3*MinPoints && !seen[mMax] {
		out = append(out, mMax)
	}
	sort.Ints(out)
	return out, nil
}

func TauGrid(n int, tau0 float64, pointsPerDecade int) ([]float64, error) {
	ms, err := TauGridM(n, pointsPerDecade)
	if err != nil {
		return nil, err
	}
	taus := make([]float64, len(ms))
	for i, m := range ms {
		taus[i] = float64(m) * tau0
	}
	return taus, nil
}
