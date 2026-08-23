package ovarl

import (
	"fmt"
	"math"
	"sort"
)

// TauGridOptions 控制 τ 网格的生成。默认值见 DefaultTauGridOptions。
type TauGridOptions struct {
	// PointsPerDecade 是每个数量级（decade）取多少个 τ 点。≤0 时用 8。
	PointsPerDecade int
}

// DefaultTauGridOptions 返回默认 τ 网格参数：每 decade 8 个点。
func DefaultTauGridOptions() TauGridOptions {
	return TauGridOptions{PointsPerDecade: 8}
}

// MaxTauM 返回允许的最大块长 m = floor(N/3)。这是"τ 不能超过记录长度
// 1/3"的直接表达。
func MaxTauM(n int) int {
	if n < 0 {
		return 0
	}
	return n / 3
}

// RecordLength 返回记录长度 T = N·τ0。
func RecordLength(n int, tau0 float64) float64 {
	return float64(n) * tau0
}

// TauGridM 生成一组升序、去重的块长 m（τ = m·τ0）供曲线核算使用。
//
// m 从 1 到 floor(N/3)，在 log10 尺度上按每 decade PointsPerDecade 个点
// 均匀取候选，四舍五入到整数后去重。这样短 τ 端点密、长 τ 端点疏，
// 与 log–log 斜率识别的需要一致。至少包含 m = 1；若 N ≥ 12 则保证包含
// 最大允许块长 floor(N/3)。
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
	out := takeGridScratch()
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
	putGridScratch(out)
	return out, nil
}

// TauGrid 与 TauGridM 相同，但直接返回物理平均时间 τ = m·τ0（秒）。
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
