// Package frac 负责频率偏差与相位数据的读取、转换、合成与重采样。
//
// 用户以 JSON 给出等间隔采样序列，字段含数据种类（钟差 phase 或频率偏差
// fractional-frequency）、采样间隔 τ0 与采样值列表。phase 数据在进入重叠
// Allan 核算前先转成频率偏差 y_k = (x_{k+1} − x_k)/τ0，即"相邻频率平均"
// 所用的输入。
//
// 本包还提供白频率噪声合成（生成 example/white-freq.json）、零阶保持
// 重采样（交叉规则：τ0 减半）与振幅缩放（交叉规则：振幅加倍）。
package frac

import (
	"fmt"
	"math"
)

// Kind 是采样数据的物理含义。
type Kind int

const (
	// KindFractionalFrequency 是频率偏差 y(t)，无量纲，重叠 Allan 的
	// 直接输入。
	KindFractionalFrequency Kind = iota
	// KindPhase 是相位/钟差 x(t)（秒），先转频率再核算。
	KindPhase
)

// ParseKind 把字符串解析为 Kind。接受 "fractional-frequency"、
// "frequency"、"freq" 与 "phase"；大小写不敏感。空串默认频率偏差。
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

// String 返回 Kind 的规范文本。
func (k Kind) String() string {
	switch k {
	case KindPhase:
		return "phase"
	default:
		return "fractional-frequency"
	}
}

// Series 是一段等间隔采样记录。
type Series struct {
	// Name 是记录的显示名，来自 JSON 的 name 字段。
	Name string
	// Kind 是数据种类（相位或频率偏差）。
	Kind Kind
	// Tau0 是采样间隔（秒），必须为正。
	Tau0 float64
	// Data 是采样值，等间隔。
	Data []float64
}

// Length 返回采样点数。
func (s *Series) Length() int {
	if s == nil {
		return 0
	}
	return len(s.Data)
}

// Validate 做基础数据校验：非空、有限、τ0 为正。点数下限（≥4）由
// ovarl.Validate 在核算时检查，这里只保证数据本身可读。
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

// Frequencies 返回频率偏差序列。phase 数据按 y_k = (x_{k+1} − x_k)/τ0
// 转换，长度比原序列少 1；频率数据原样返回（拷贝，避免别名）。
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
