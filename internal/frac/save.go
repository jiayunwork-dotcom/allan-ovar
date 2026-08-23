package frac

import (
	"fmt"
	"io"
)

// Save 是 WriteFile 的 io.Writer 版本，便于测试与管道场景。
func Save(w io.Writer, s *Series) error {
	data, err := Marshal(s)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	if err != nil {
		return fmt.Errorf("写出算例 JSON 失败：%w", err)
	}
	return nil
}

// Describe 返回一行记录摘要：名称、种类、N 与 τ0。
func (s *Series) Describe() string {
	if s == nil {
		return "nil"
	}
	return fmt.Sprintf("%s（%s，N=%d，τ0=%s）",
		s.Name, s.Kind.String(), len(s.Data), formatTau(s.Tau0))
}

// Copy 返回序列的深拷贝，避免后续缩放/重采样污染原数据。
func (s *Series) Copy() *Series {
	if s == nil {
		return nil
	}
	out := &Series{
		Name: s.Name,
		Kind: s.Kind,
		Tau0: s.Tau0,
		Data: make([]float64, len(s.Data)),
	}
	copy(out.Data, s.Data)
	return out
}

func formatTau(t float64) string {
	if t >= 1e-3 && t < 1e4 {
		return fmt.Sprintf("%.6g s", t)
	}
	return fmt.Sprintf("%.3e s", t)
}
