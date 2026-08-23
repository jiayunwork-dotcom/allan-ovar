package frac

import (
	"fmt"
	"math"
)

// SampleHold 用零阶保持（sample-and-hold）把序列加密 factor 倍：每个原
// 样点复制 factor 次。新采样间隔变为 τ0/factor。factor 必须 ≥ 2。
//
// 零阶保持对应"对同一分段常数物理过程在更细网格上重新采样"：离散序列
// 仍精确表示原物理过程，因此相同物理平均时间 τ 上的重叠 Allan 方差在
// 重采样前后应一致（交叉规则）。
func SampleHold(y []float64, factor int) ([]float64, error) {
	if factor < 2 {
		return nil, fmt.Errorf("加密因子必须 ≥ 2，实际 %d", factor)
	}
	if len(y) == 0 {
		return nil, fmt.Errorf("采样数据为空")
	}
	out := make([]float64, 0, len(y)*factor)
	for _, v := range y {
		for k := 0; k < factor; k++ {
			out = append(out, v)
		}
	}
	return out, nil
}

// HalveTau0 返回采样间隔减半（τ0/2）的序列，物理过程不变（零阶保持）。
// 数据点数变为 2 倍。用于交叉规则"只把采样间隔 τ0 减半"的验证。
func (s *Series) HalveTau0() (*Series, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	held, err := SampleHold(s.Data, 2)
	if err != nil {
		return nil, err
	}
	return &Series{
		Name: s.Name + "-tau0-halved",
		Kind: s.Kind,
		Tau0: s.Tau0 / 2,
		Data: held,
	}, nil
}

// ResampleWithFactor 是 SampleHold 的 Series 版本。
func ResampleWithFactor(s *Series, factor int) (*Series, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	held, err := SampleHold(s.Data, factor)
	if err != nil {
		return nil, err
	}
	return &Series{
		Name: fmt.Sprintf("%s-x%d", s.Name, factor),
		Kind: s.Kind,
		Tau0: s.Tau0 / float64(factor),
		Data: held,
	}, nil
}

// PhysicalTau 返回给定采样间隔下块长 m 对应的物理时间 m·τ0。
func PhysicalTau(m int, tau0 float64) float64 {
	return float64(m) * tau0
}

// SamePhysicalTau 判断两条曲线是否覆盖相同物理时间跨度，用于重采样
// 一致性检查的预筛。
func SamePhysicalTau(curveTaus []float64, tau0A float64, tau0B float64) bool {
	if len(curveTaus) == 0 || tau0A <= 0 || tau0B <= 0 {
		return false
	}
	// 两条曲线在共同物理 τ 上对齐需要 m_A·τ0A = m_B·τ0B。
	ok := 0
	for _, t := range curveTaus {
		mA := int(math.Round(t / tau0A))
		mB := int(math.Round(t / tau0B))
		if math.Abs(float64(mA)*tau0A-float64(mB)*tau0B) <= 1e-9*math.Max(t, 1) {
			ok++
		}
	}
	return ok > 0
}
