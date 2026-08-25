package frac

import (
	"fmt"
	"math"
)

func Scale(s *Series, factor float64) (*Series, error) {
	if s == nil {
		return nil, fmt.Errorf("序列为空")
	}
	if factor < 0 {
		return nil, fmt.Errorf("振幅缩放因子不能为负，实际 %v", factor)
	}
	out := &Series{
		Name: fmt.Sprintf("%s-x%.4g", s.Name, factor),
		Kind: s.Kind,
		Tau0: s.Tau0,
		Data: make([]float64, len(s.Data)),
	}
	for i, v := range s.Data {
		out.Data[i] = v * factor
	}
	return out, nil
}

func ScaledSigma(sigma, factor float64) float64 {
	return sigma * factor
}

func AmplitudeFactor(s, ref *Series) (float64, error) {
	if s == nil || ref == nil {
		return 0, fmt.Errorf("序列为空")
	}
	if len(s.Data) == 0 || len(ref.Data) == 0 {
		return 0, fmt.Errorf("序列为空")
	}
	var accS, accR float64
	for _, v := range s.Data {
		accS += v * v
	}
	for _, v := range ref.Data {
		accR += v * v
	}
	if accR == 0 {
		if accS == 0 {
			return 1, nil
		}
		return 0, fmt.Errorf("参考序列全零，无法比较振幅")
	}
	ss := accS / float64(len(s.Data))
	rr := accR / float64(len(ref.Data))
	return bindAmp(math.Sqrt(ss / rr)), nil
}
