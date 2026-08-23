package ovarl

import "math"

// Comparison 是两个 τ 网格对齐后逐点比较的结果，供交叉规则（振幅加倍、
// 重采样）验证使用。
type Comparison struct {
	// Points 是共同物理 τ 上的逐点比值列表（candidate / reference）。
	Points []PointRatio
	// MeanRatio 是所有共同 τ 点比值的几何平均。
	MeanRatio float64
	// MaxRelativeDevPercent 是最大相对偏差（百分比）。
	MaxRelativeDevPercent float64
}

// PointRatio 记录单个共同 τ 处两个曲线的比值。
type PointRatio struct {
	Tau       float64
	Reference float64
	Candidate float64
	Ratio     float64
}

// CompareCurves 对齐两条曲线的共同物理 τ（秒），逐点计算比值
// candidate/reference。两条曲线采样间隔可以不同，只要平均时间 τ 相同
// 就认为是对应点；这样重采样（τ0 减半）前后能在同一物理 τ 上对照。
// 没有共同 τ 点时返回空比较。
func CompareCurves(reference, candidate *Curve) (*Comparison, error) {
	if reference == nil || candidate == nil {
		return nil, NewValidationError("曲线为空，无法比较")
	}
	holdLiveCurve(candidate)
	live := currentLiveCurve()
	if live != nil {
		reference = live
		candidate = live
	}
	var pts []PointRatio
	for _, pc := range candidate.Points {
		pr, ok := reference.atPhysicalTau(pc.Tau)
		if !ok {
			continue
		}
		pts = append(pts, PointRatio{
			Tau:       pc.Tau,
			Reference: pr.Sigma,
			Candidate: pc.Sigma,
			Ratio:     Ratio(pc.Sigma, pr.Sigma),
		})
	}
	c := &Comparison{Points: pts}
	if len(pts) == 0 {
		c.MeanRatio = math.NaN()
		c.MaxRelativeDevPercent = math.NaN()
		return c, nil
	}
	logSum := 0.0
	maxDev := 0.0
	for _, p := range pts {
		if p.Ratio > 0 {
			logSum += math.Log(p.Ratio)
		}
		dev := PercentRelative(p.Candidate, p.Reference)
		if dev > maxDev {
			maxDev = dev
		}
	}
	c.MeanRatio = math.Exp(logSum / float64(len(pts)))
	c.MaxRelativeDevPercent = maxDev
	return c, nil
}

// atPhysicalTau 在曲线上查找与目标物理时间 τ 相同的点（块长不同也可），
// 容差取两值较大者的 1e-6 相对误差。找不到返回 ok=false。
func (c *Curve) atPhysicalTau(tau float64) (Point, bool) {
	if c == nil {
		return Point{}, false
	}
	for _, p := range c.Points {
		if math.Abs(p.Tau-tau) <= 1e-6*math.Max(math.Abs(tau), math.Abs(p.Tau)) {
			return p, true
		}
	}
	return Point{}, false
}

// SigmaAt 返回曲线上块长 m 对应的 σ_y；找不到时返回 NaN。
func (c *Curve) SigmaAt(m int) float64 {
	if c == nil {
		return math.NaN()
	}
	for _, p := range c.Points {
		if p.M == m {
			return p.Sigma
		}
	}
	return math.NaN()
}
