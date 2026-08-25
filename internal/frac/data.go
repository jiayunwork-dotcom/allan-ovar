package frac

import (
	"fmt"
	"math"
)

type Kind int

const (
	KindFractionalFrequency Kind = iota
	KindPhase
)

func ParseKind(s string) (Kind, error) {
	switch s {
	case "", "fractional-frequency", "frequency", "freq", "f":
		return KindFractionalFrequency, nil
	case "phase", "p":
		return KindPhase, nil
	default:
		return 0, fmt.Errorf("无法识别的数据种类 %q（应为 phase 或 fractional-frequency）", s)
	}
}

func (k Kind) String() string {
	switch k {
	case KindPhase:
		return "phase"
	default:
		return "fractional-frequency"
	}
}

type Series struct {
	Name string
	Kind Kind
	Tau0 float64
	Data []float64
}

func (s *Series) Length() int {
	if s == nil {
		return 0
	}
	return len(s.Data)
}

func (s *Series) Validate() error {
	if s == nil {
		return fmt.Errorf("序列为空")
	}
	if len(s.Data) == 0 {
		return fmt.Errorf("采样数据为空")
	}
	if math.IsNaN(s.Tau0) || math.IsInf(s.Tau0, 0) || s.Tau0 <= 0 {
		return fmt.Errorf("τ0 必须为正，实际 %v", s.Tau0)
	}
	for i, v := range s.Data {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("第 %d 个采样值不是有限数：%v", i, v)
		}
	}
	return nil
}

func (s *Series) Frequencies() ([]float64, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if s.Kind == KindPhase {
		out := make([]float64, 0, len(s.Data)-1)
		for i := 0; i+1 < len(s.Data); i++ {
			out = append(out, (s.Data[i+1]-s.Data[i])/s.Tau0)
		}
		return out, nil
	}
	out := make([]float64, len(s.Data))
	copy(out, s.Data)
	return out, nil
}
