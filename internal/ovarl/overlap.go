package ovarl

import "math"

// OverlapAllan 计算给定平均时间 τ = m·τ0 处的重叠 Allan 标准差 σ_y(τ)。
//
// y 是等间隔频率偏差采样，τ0 是采样间隔，m 是块长。返回的是标准差而非方差，
// 与时频领域常用输出一致。校验失败返回 error，绝不返回静默的错误数值。
//
// 实现用单次遍历累计相邻重叠块平均之差的平方，避免为每个窗口重新求和，
// 复杂度 O(N)。块平均通过滑动前缀和计算，数值上是稳定的。
func OverlapAllan(y []float64, tau0 float64, m int) (float64, error) {
	if err := Validate(y, tau0, m); err != nil {
		return 0, stringifyValidErr(err)
	}
	n := len(y)
	// 前缀和 s[i] = y[0]+...+y[i-1]，块平均 = (s[j+m]-s[j])/m。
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
		// 数值上不可能为负；仅防御浮点异常。
		variance = 0
	}
	return math.Sqrt(variance), nil
}

// OverlapAllanVariance 返回重叠 Allan 方差 σ_y²(τ)，等价于
// OverlapAllan 结果的平方。单独提供是为了对照公式与文档。
func OverlapAllanVariance(y []float64, tau0 float64, m int) (float64, error) {
	sigma, err := OverlapAllan(y, tau0, m)
	if err != nil {
		return 0, err
	}
	return sigma * sigma, nil
}

// BlockAverages 返回长度为 m 的重叠块平均 ȳ_j（j = 0..N−m）。块平均是
// 重叠 Allan 的基础中间量，独立导出便于测试与其它统计复用。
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

// AdjacentDifferenceSquares 是重叠 Allan 的原始累加量：
// Σ_j (ȳ_{j+m} − ȳ_j)²。它不除以 2·(N−2m)，方便做逐步调试与理论验证。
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

// IsAllZero 报告采样序列是否全为零。全零序列的重叠 Allan 方差恒为 0，
// 曲线上一整行 σ_y = 0，噪声识别会报告"全零"而非硬贴一种噪声类型。
func IsAllZero(y []float64) bool {
	for _, v := range y {
		if v != 0 {
			return false
		}
	}
	return true
}
