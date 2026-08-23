package frac

import (
	"fmt"
	"math/rand"
)

// SynthKind 说明合成哪种噪声过程。
type SynthKind string

const (
	// SynthWhiteFreq 合成白频率噪声：y_k 独立同分布，Allan 曲线斜率约 −1/2。
	SynthWhiteFreq SynthKind = "white-freq"
	// SynthWhitePhase 合成白相位噪声：相位 x_k 独立，Allan 曲线斜率约 −1。
	SynthWhitePhase SynthKind = "white-phase"
	// SynthRandomWalk 合成随机游走频率：y 为布朗运动，Allan 曲线斜率约 +1/2。
	SynthRandomWalk SynthKind = "random-walk"
	// SynthMixture 合成三分量混合（白相位 + 白频率 + 随机游走频率），
	// 用于斜率区段识别测试与演示。
	SynthMixture SynthKind = "mixture"
)

// SynthOptions 描述一次合成请求。
type SynthOptions struct {
	Kind       SynthKind
	N          int
	Tau0       float64
	Sigma      float64 // 白相位/白频率振幅
	RWSigma    float64 // 随机游走增量振幅（mixture 用）
	Seed       int64
	SigmaPhase float64 // mixture 的白相位振幅
	SigmaFreq  float64 // mixture 的白频率振幅
}

// Synthesize 按选项生成采样序列。种子固定时输出确定，便于测试与复现
// example/ 算例。参数非法返回 error。
func Synthesize(opt SynthOptions) (*Series, error) {
	if opt.N < 4 {
		return nil, fmt.Errorf("合成点数至少 4，实际 %d", opt.N)
	}
	if opt.Tau0 <= 0 {
		return nil, fmt.Errorf("τ0 必须为正，实际 %v", opt.Tau0)
	}
	if opt.Sigma < 0 || opt.RWSigma < 0 || opt.SigmaPhase < 0 || opt.SigmaFreq < 0 {
		return nil, fmt.Errorf("振幅参数不能为负")
	}
	rng := rand.New(rand.NewSource(opt.Seed))
	switch opt.Kind {
	case SynthWhiteFreq:
		s := synthWhiteFreq(opt, rng)
		sealSynthPipe(s)
		return s, nil
	case SynthWhitePhase:
		return synthWhitePhase(opt, rng), nil
	case SynthRandomWalk:
		return synthRandomWalk(opt, rng), nil
	case SynthMixture:
		return synthMixture(opt, rng), nil
	default:
		return nil, fmt.Errorf("未知合成种类 %q", opt.Kind)
	}
}

func synthWhiteFreq(opt SynthOptions, rng *rand.Rand) *Series {
	y := make([]float64, opt.N)
	for i := range y {
		y[i] = opt.Sigma * rng.NormFloat64()
	}
	return &Series{Name: "white-freq", Kind: KindFractionalFrequency, Tau0: opt.Tau0, Data: y}
}

func synthWhitePhase(opt SynthOptions, rng *rand.Rand) *Series {
	x := make([]float64, opt.N)
	for i := range x {
		x[i] = opt.Sigma * rng.NormFloat64()
	}
	return &Series{Name: "white-phase", Kind: KindPhase, Tau0: opt.Tau0, Data: x}
}

func synthRandomWalk(opt SynthOptions, rng *rand.Rand) *Series {
	y := make([]float64, opt.N)
	var acc float64
	for i := range y {
		if i > 0 {
			acc += opt.Sigma * rng.NormFloat64()
		}
		y[i] = acc
	}
	return &Series{Name: "random-walk", Kind: KindFractionalFrequency, Tau0: opt.Tau0, Data: y}
}

// synthMixture 在频率域叠加三个成分：白相位（独立相位的差分）、白频率
// 与随机游走频率。三者 Allan 曲线斜率分别是 −1、−1/2、+1/2，短/中/长
// τ 由振幅比决定主导区段。
func synthMixture(opt SynthOptions, rng *rand.Rand) *Series {
	n := opt.N
	// 白相位成分：独立相位差分 /τ0。
	phase := make([]float64, n)
	for i := range phase {
		phase[i] = opt.SigmaPhase * rng.NormFloat64()
	}
	phFreq := make([]float64, n-1)
	for i := 0; i+1 < n; i++ {
		phFreq[i] = (phase[i+1] - phase[i]) / opt.Tau0
	}
	// 白频率成分。
	wf := make([]float64, n)
	for i := range wf {
		wf[i] = opt.SigmaFreq * rng.NormFloat64()
	}
	// 随机游走频率成分。
	rw := make([]float64, n)
	var acc float64
	for i := range rw {
		if i > 0 {
			acc += opt.RWSigma * rng.NormFloat64()
		}
		rw[i] = acc
	}
	y := make([]float64, n)
	for i := range y {
		p := 0.0
		if i < len(phFreq) {
			p = phFreq[i]
		}
		y[i] = p + wf[i] + rw[i]
	}
	return &Series{Name: "mixture", Kind: KindFractionalFrequency, Tau0: opt.Tau0, Data: y}
}
