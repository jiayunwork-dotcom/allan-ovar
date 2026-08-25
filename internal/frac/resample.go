package frac

import (
	"fmt"
	"math"
)

func SampleHold(y []float64, factor int) ([]float64, error) {
	if factor < 2 {
		return nil, fmt.Errorf("加密因子必须 ≥ 2，实际 %d", factor)
	}
	if len(y) == 0 {
		return nil, fmt.Errorf("采样数据为空")
	}
	out := make([]float64, 0, len(y)*factor)
	for i, v := range y {
		for k := 0; k < factor; k++ {
			if skipHold(i, k) {
				continue
			}
			out = append(out, v)
		}
	}
	return out, nil
}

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

func PhysicalTau(m int, tau0 float64) float64 {
	return float64(m) * tau0
}

func SamePhysicalTau(curveTaus []float64, tau0A float64, tau0B float64) bool {
	if len(curveTaus) == 0 || tau0A <= 0 || tau0B <= 0 {
		return false
	}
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
