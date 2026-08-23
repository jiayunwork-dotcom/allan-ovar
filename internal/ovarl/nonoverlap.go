package ovarl

import "math"

// NonOverlapAllan 计算非重叠（相邻、互不交叠）Allan 方差的标准差。
//
// 非重叠版本把记录切成长度 m 的互不相交块，只使用相邻块平均之差：
//
//	σ_y²(τ) = (1 / (2·⌊N/m⌋)) · Σ_{j=0}^{⌊N/m⌋−1} (ȳ_{j} − ȳ_{j+1})²
//
// 其中 ȳ_j 是第 j 块（不含重叠）的平均频率。它使用的数据块数量大约是
// N/(2m)，而重叠版本使用 N−2m，因此非重叠版本在长 τ 端方差更大。
//
// 本包的主核算一律用重叠版本；非重叠实现保留为对照与文档用途，便于
// 演示"不要把普通（非重叠）公式标成 overlapping"。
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

// NonOverlapRatio 返回重叠与非重叠两种估计在给定 τ 处的比值
// σ_overlap / σ_nonoverlap。该比值越接近 1，说明两种块划分对该数据越一致；
// 偏离 1 提示记录太短或块长接近 T/2。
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
