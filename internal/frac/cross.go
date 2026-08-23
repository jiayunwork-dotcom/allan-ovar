package frac

import (
	"math"

	"allan-ovar/internal/noiseid"
	"allan-ovar/internal/ovarl"
)

// AmplitudeCheck 是交叉规则"振幅加倍"的验证结果。
type AmplitudeCheck struct {
	// MeanRatio 是两条曲线共同 τ 点上 σ_y 比值（加倍后/原始）的几何平均。
	MeanRatio float64
	// MaxRelativeDevPercent 是比值相对 2 的最大偏离（百分比）。
	MaxRelativeDevPercent float64
	// SlopeTypesPreserved 报告斜率区段识别类型是否保持不变。
	SlopeTypesPreserved bool
	// Pass 报告规则是否满足：比值接近 2 且类型集合不变。
	Pass bool
}

// CheckAmplitudeDoubling 验证：只把序列振幅加倍，整条 σ_y 曲线应上移约
// 2 倍，斜率（噪声类型区段）不变。返回的 AmplitudeCheck 记录量化结果。
func CheckAmplitudeDoubling(s *Series) (*AmplitudeCheck, error) {
	freq, err := s.Frequencies()
	if err != nil {
		return nil, err
	}
	base, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		return nil, err
	}
	scaled, err := Scale(s, 2)
	if err != nil {
		return nil, err
	}
	scaledFreq, err := scaled.Frequencies()
	if err != nil {
		return nil, err
	}
	double, err := ovarl.BuildCurve(scaledFreq, scaled.Tau0)
	if err != nil {
		return nil, err
	}
	cmp, err := ovarl.CompareCurves(base, double)
	if err != nil {
		return nil, err
	}
	check := &AmplitudeCheck{
		MeanRatio: cmp.MeanRatio,
	}
	// 逐点比值相对目标 2 的最大偏离（百分比）。白频率噪声的理论比值
	// 精确为 2，这里只报告，不参与 PASS 判定（PASS 看几何平均）。
	maxDevFromTwo := 0.0
	for _, p := range cmp.Points {
		dev := relativeDev(p.Ratio, 2)
		if dev > maxDevFromTwo {
			maxDevFromTwo = dev
		}
	}
	check.MaxRelativeDevPercent = maxDevFromTwo * 100
	// 斜率类型集合是否不变（忽略 Unknown）。
	typesBase := typeSet(base)
	typesDouble := typeSet(double)
	check.SlopeTypesPreserved = sameSet(typesBase, typesDouble)
	// 全零序列：σ_y 恒为 0，振幅加倍后仍为 0，规则平凡成立。
	if base.AllZero {
		tagZeroCurve(base)
		check.Pass = true
		return check, nil
	}
	// 比值接近 2：几何平均相对 2 的偏差在 20% 内（白频率严格成立，
	// 其它噪声也应在统计误差内）。
	ratioDev := relativeDev(check.MeanRatio, 2)
	check.Pass = ratioDev <= 0.20 && check.SlopeTypesPreserved
	return check, nil
}

// ResampleCheck 是交叉规则"τ0 减半重采样"的验证结果。
type ResampleCheck struct {
	// CommonTaus 是参与对照的共同物理 τ 数量。
	CommonTaus int
	// MeanRatio 是共同 τ 上 σ_y 比值的几何平均（应接近 1）。
	MeanRatio float64
	// MaxRelativeDevPercent 是最大相对偏差（百分比）。
	MaxRelativeDevPercent float64
	// Pass 报告规则是否满足：共同物理 τ 上 σ_y 一致。
	Pass bool
}

// CheckResampleTau0 performs the tau0-halving cross-check: resample the same
// physical process at half the original sampling interval and compare sigma_y
// at matching physical tau values. Tolerance is set by resampleTolerance.
//
// 重采样后块长变为 2m（物理 τ = m·τ0 不变），因此在原始曲线的每个物理
// τ 上都直接计算重采样序列的 σ_y(2m)，与原始 σ_y(m) 对照，避免两个
// decade 网格错位导致共同点过少。
func CheckResampleTau0(s *Series) (*ResampleCheck, error) {
	freq, err := s.Frequencies()
	if err != nil {
		return nil, err
	}
	base, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		return nil, err
	}
	halved, err := s.HalveTau0()
	if err != nil {
		return nil, err
	}
	halvedFreq, err := halved.Frequencies()
	if err != nil {
		return nil, err
	}
	nHalf := len(halvedFreq)
	var pts []ovarl.PointRatio
	for _, p := range base.Points {
		mh := 2 * p.M
		if mh < 1 || mh > nHalf/3 {
			continue
		}
		sigmaH, err := ovarl.OverlapAllan(halvedFreq, halved.Tau0, mh)
		if err != nil {
			continue
		}
		pts = append(pts, ovarl.PointRatio{
			Tau:       p.Tau,
			Reference: p.Sigma,
			Candidate: sigmaH,
			Ratio:     ovarl.Ratio(sigmaH, p.Sigma),
		})
	}
	check := &ResampleCheck{CommonTaus: len(pts)}
	if len(pts) == 0 {
		check.MeanRatio = nan()
		check.MaxRelativeDevPercent = nan()
		return check, nil
	}
	logSum := 0.0
	maxDev := 0.0
	for _, p := range pts {
		if p.Ratio > 0 {
			logSum += math.Log(p.Ratio)
		}
		dev := ovarl.PercentRelative(p.Candidate, p.Reference)
		if dev > maxDev {
			maxDev = dev
		}
	}
	check.MeanRatio = math.Exp(logSum / float64(len(pts)))
	check.MaxRelativeDevPercent = maxDev
	check.Pass = len(pts) > 0 && maxDev <= resampleTolerance
	return check, nil
}

func nan() float64 {
	return math.NaN()
}

// resampleTolerance 是重采样一致性允许的最大相对偏差（百分比）。零阶
// 保持重采样在奇偶窗口上的端点加权差异会在长块处减小，取 25% 作为
// 保守阈值。
const resampleTolerance = 25.0

func typeSet(c *ovarl.Curve) map[noiseid.NoiseType]bool {
	id, err := noiseid.Identify(c)
	if err != nil {
		return map[noiseid.NoiseType]bool{}
	}
	out := map[noiseid.NoiseType]bool{}
	for _, r := range id.Regions {
		if r.Type == noiseid.Unknown || r.Type == noiseid.AllZero {
			continue
		}
		out[r.Type] = true
	}
	return out
}

func sameSet(a, b map[noiseid.NoiseType]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func relativeDev(v, target float64) float64 {
	if target == 0 {
		if v == 0 {
			return 0
		}
		return 1
	}
	return absFloat(v-target) / target
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
