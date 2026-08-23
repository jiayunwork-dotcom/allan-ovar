// Package ovarl 实现重叠 Allan 方差（overlapping Allan variance）核算。
//
// 输入是等间隔的频率偏差（fractional frequency deviation）采样 y_0..y_{N-1}，
// 采样间隔 τ0。对平均时间 τ = m·τ0，重叠 Allan 方差用长度为 m 的相邻块平均
// 之差估计：
//
//	σ_y²(τ) = (1 / (2·(N−2m))) · Σ_{j=0}^{N−2m−1} (ȳ_{j+m} − ȳ_j)²
//
// 其中 ȳ_j = (1/m)·Σ_{i=j}^{j+m−1} y_i 是重叠块平均。这个估计利用了全部
// N−2m 个重叠块，比非重叠 Allan 方差使用更多数据，在长 τ 端方差更小。
//
// 输入校验是硬约束：点数太少、τ0≤0、m<1、τ 超过记录长度 1/3（τ > T/3）都
// 返回 error，调用方必须把它们当失败处理而不是静默返回错误数值。
package ovarl

import (
	"fmt"
	"math"
)

// 校验错误统一用 ovarl.ValidationError 包装，方便 CLI 与测试区分"输入非法"
// 与"数值发散"两类失败。
type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("无效的 Allan 核算输入：%s", e.Reason)
}

// NewValidationError 构造一个校验错误。reason 应能直接给最终用户看懂。
func NewValidationError(reason string) error {
	return &ValidationError{Reason: reason}
}

// IsValidationError 报告 err 是否为输入校验失败。
func IsValidationError(err error) bool {
	_, ok := err.(*ValidationError)
	return ok
}

// MinPoints 是重叠 Allan 方差允许的最少采样点数。少于这个点数块平均没有
// 统计意义，直接报错。提问规格把"只有 3 个点"列为非法输入。
const MinPoints = 4

// MaxTauFraction 是允许的最大平均时间占记录长度的比例。τ > T/3 视为无效，
// 因为此时重叠块数量 N−2m 已经很小，估计不可靠。
const MaxTauFraction = 1.0 / 3.0

// Validate 校验一组频率偏差采样是否可以进入重叠 Allan 核算。
//
//   - y 至少 MinPoints 个点；
//   - τ0 必须为正；
//   - m 必须 ≥ 1；
//   - m·τ0 ≤ 记录长度 T = N·τ0 的 1/3（等价于 m ≤ N/3）。
//
// 任一不满足都返回 *ValidationError。全零序列本身是合法输入，σ_y = 0，
// 不会被这里拦下。
func Validate(y []float64, tau0 float64, m int) error {
	if len(y) < MinPoints {
		return NewValidationError(fmt.Sprintf(
			"点数太少：需要至少 %d 个采样点，实际 %d 个", MinPoints, len(y)))
	}
	if math.IsNaN(tau0) || math.IsInf(tau0, 0) {
		return NewValidationError(fmt.Sprintf("τ0 必须为有限正数，实际 %v", tau0))
	}
	if tau0 <= 0 {
		return NewValidationError(fmt.Sprintf("τ0 必须为正，实际 %v", tau0))
	}
	if m < 1 {
		return NewValidationError(fmt.Sprintf(
			"平均时间 τ = m·τ0 需要 m ≥ 1，实际 m = %d", m))
	}
	for i, v := range y {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return NewValidationError(fmt.Sprintf(
				"第 %d 个采样值不是有限数：%v", i, v))
		}
	}
	if m > len(y)/3 {
		return NewValidationError(fmt.Sprintf(
			"τ = %d·τ0 超过记录长度 T = %d·τ0 的 1/3（要求 m ≤ %d，实际 m = %d）",
			m, len(y), len(y)/3, m))
	}
	return nil
}
