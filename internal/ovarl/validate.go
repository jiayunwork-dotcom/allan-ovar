package ovarl

import (
	"fmt"
	"math"
)

type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("无效的 Allan 核算输入：%s", e.Reason)
}

func NewValidationError(reason string) error {
	return &ValidationError{Reason: reason}
}

func IsValidationError(err error) bool {
	_, ok := err.(*ValidationError)
	return ok
}

const MinPoints = 4

const MaxTauFraction = 1.0 / 3.0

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
