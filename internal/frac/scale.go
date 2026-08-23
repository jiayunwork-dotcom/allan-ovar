package frac

import (
	"fmt"
	"math"
)

// Scale 把序列振幅整体乘以 factor，返回新 Series（不修改原数据）。
// factor 为负返回 error——负振幅没有物理意义，直接拒绝而不是静默反转。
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

// ScaledSigma 返回给定 σ 缩放后的值，是 Scale 的标量版本。
func ScaledSigma(sigma, factor float64) float64 {
	return sigma * factor
}

// AmplitudeFactor 返回序列与参考序列的 RMS 之比。该比值用于交叉规则
// 检查：白频率振幅加倍应让 RMS 与整条 σ_y 曲线同步上移约 2 倍。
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
	return math.Sqrt(ss / rr), nil
}
