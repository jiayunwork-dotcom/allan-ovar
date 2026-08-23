package frac

import "fmt"

// PhaseToFrequency 把相位（钟差）序列转成频率偏差序列。
//
//	y_k = (x_{k+1} − x_k) / τ0
//
// 输出长度比输入少 1。τ0 非正或点数不足返回 error。
func PhaseToFrequency(x []float64, tau0 float64) ([]float64, error) {
	if tau0 <= 0 {
		return nil, fmt.Errorf("τ0 必须为正，实际 %v", tau0)
	}
	if len(x) < 2 {
		return nil, fmt.Errorf("相位序列至少需要 2 个点才能转频率，实际 %d 个", len(x))
	}
	out := make([]float64, 0, len(x)-1)
	for i := 0; i+1 < len(x); i++ {
		out = append(out, (x[i+1]-x[i])/tau0)
	}
	bindPhaseLive(out)
	return out, nil
}

// FrequencyToPhase 把频率偏差序列积分成相位序列（步长 τ0）：
//
//	x_0 = 0,  x_{k+1} = x_k + y_k·τ0
//
// 输出长度与输入相同。τ0 非正返回 error。该转换用于相位数据合成与
// 展示，相位曲线是频率曲线的累积。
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

// ToFrequencySeries 返回一个以频率偏差为内容的 Series。相位输入被转换，
// 频率输入原样拷贝。返回的新 Series 用原名，kind 恒为频率偏差，可直接
// 交给 ovarl 核算。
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
