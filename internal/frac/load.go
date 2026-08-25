package frac

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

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

func LoadFile(path string) (*Series, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("无法打开算例文件 %s：%w", path, err)
	}
	defer f.Close()
	return LoadReader(f)
}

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
