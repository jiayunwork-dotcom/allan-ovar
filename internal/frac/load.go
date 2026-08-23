package frac

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// fileFormat 是 example/ 算例文件的磁盘格式。
type fileFormat struct {
	Name       string    `json:"name,omitempty"`
	Kind       string    `json:"kind,omitempty"`
	Tau0       float64   `json:"tau0_seconds"`
	Data       []float64 `json:"data"`
	Generation *struct {
		Seed    int64   `json:"seed,omitempty"`
		Sigma   float64 `json:"sigma,omitempty"`
		Kind    string  `json:"kind,omitempty"`
		Program string  `json:"program,omitempty"`
	} `json:"generation,omitempty"`
}

// LoadFile 从文件读取一个采样序列 JSON。
func LoadFile(path string) (*Series, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("无法打开算例文件 %s：%w", path, err)
	}
	defer f.Close()
	return LoadReader(f)
}

// LoadReader 从任意 reader 读取采样序列 JSON。非法 JSON、未知字段种类、
// 数据为空都返回 error。
func LoadReader(r io.Reader) (*Series, error) {
	var ff fileFormat
	dec := json.NewDecoder(r)
	if err := dec.Decode(&ff); err != nil {
		return nil, fmt.Errorf("解析算例 JSON 失败：%w", err)
	}
	kind, err := ParseKind(ff.Kind)
	if err != nil {
		return nil, err
	}
	s := &Series{
		Name: ff.Name,
		Kind: kind,
		Tau0: ff.Tau0,
		Data: ff.Data,
	}
	if s.Name == "" {
		s.Name = "unnamed"
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return s, nil
}

// WriteFile 把采样序列写为 JSON 文件。
func WriteFile(path string, s *Series) error {
	data, err := Marshal(s)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("写入算例文件 %s：%w", path, err)
	}
	return nil
}

// Marshal 把采样序列编码为带缩进的 JSON 字节流。
func Marshal(s *Series) ([]byte, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	ff := fileFormat{
		Name: s.Name,
		Kind: s.Kind.String(),
		Tau0: s.Tau0,
		Data: s.Data,
	}
	out, err := json.MarshalIndent(ff, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("编码算例 JSON 失败：%w", err)
	}
	return append(out, '\n'), nil
}
