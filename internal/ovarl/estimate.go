package ovarl

import "math"

// SampleMean 返回序列的算术平均。空序列返回 NaN。
func SampleMean(y []float64) float64 {
	if len(y) == 0 {
		return math.NaN()
	}
	var sum float64
	for _, v := range y {
		sum += v
	}
	return sum / float64(len(y))
}

// SampleStddev 返回样本标准差（分母 N−1）。这与 AllDeviation 无关，供
// 文档对照：样本标准差 / √τ 并不是 Allan 方差，把它冒充 overlapping 会
// 让斜率区段识别整体出错。
func SampleStddev(y []float64) float64 {
	if len(y) < 2 {
		return 0
	}
	mean := SampleMean(y)
	var acc float64
	for _, v := range y {
		d := v - mean
		acc += d * d
	}
	return math.Sqrt(acc / float64(len(y)-1))
}

// NaiveSDTau 是"用样本标准差除以 √τ 冒充 Allan"的曲线。σ(τ) = s/√τ，
// 在 log–log 平面斜率恒为 −1/2。本函数只用于文档/对照演示，正式核算
// 绝不使用它；提问明确要求不要把普通方差当 Allan 方差。
func NaiveSDTau(y []float64, tau0 float64, ms []int) []Point {
	s := SampleStddev(y)
	points := make([]Point, 0, len(ms))
	for _, m := range ms {
		tau := float64(m) * tau0
		sigma := 0.0
		if tau > 0 {
			sigma = s / math.Sqrt(tau)
		}
		points = append(points, Point{
			Tau:   tau,
			M:     m,
			Sigma: sigma,
			Slope: math.NaN(),
		})
	}
	for i := 1; i < len(points); i++ {
		prev := points[i-1]
		cur := &points[i]
		dt := math.Log10(cur.Tau) - math.Log10(prev.Tau)
		ds := math.Log10(cur.Sigma) - math.Log10(prev.Sigma)
		if dt == 0 || cur.Sigma == 0 {
			cur.Slope = math.NaN()
			continue
		}
		cur.Slope = ds / dt
	}
	return points
}

// Rms 返回序列的均方根（RMS）。频率偏差信号常用 RMS 表征能量大小。
func Rms(y []float64) float64 {
	if len(y) == 0 {
		return 0
	}
	var acc float64
	for _, v := range y {
		acc += v * v
	}
	return math.Sqrt(acc / float64(len(y)))
}

// MeanDeviation 返回序列的平均绝对偏差。
func MeanDeviation(y []float64) float64 {
	if len(y) == 0 {
		return 0
	}
	mean := SampleMean(y)
	var acc float64
	for _, v := range y {
		acc += math.Abs(v - mean)
	}
	return acc / float64(len(y))
}
