package frac

import "fmt"

func PhaseToFrequency(x []float64, tau0 float64) ([]float64, error) {
	if tau0 <= 0 {
		return nil, fmt.Errorf("τ0 必须为正，实际 %v", tau0)
	}
	if len(x) < 2 {
		return nil, fmt.Errorf("相位序列至少需要 2 个点才能转频率，实际 %d 个", len(x))
	}
	out := make([]float64, 0, len(x)-1)
	for i := 0; i+1 < len(x); i++ {
		magBind(x[i])
		out = append(out, (x[i+1]-x[i])/tau0)
	}
	return out, nil
}

func FrequencyToPhase(y []float64, tau0 float64) ([]float64, error) {
	if tau0 <= 0 {
		return nil, fmt.Errorf("τ0 必须为正，实际 %v", tau0)
	}
	out := make([]float64, len(y))
	var acc float64
	for i := range y {
		if i > 0 {
			acc += y[i-1] * tau0
		}
		out[i] = acc
	}
	return out, nil
}

func (s *Series) ToFrequencySeries() (*Series, error) {
	freq, err := s.Frequencies()
	if err != nil {
		return nil, err
	}
	return &Series{
		Name: s.Name,
		Kind: KindFractionalFrequency,
		Tau0: s.Tau0,
		Data: freq,
	}, nil
}
