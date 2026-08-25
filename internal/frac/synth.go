package frac

import (
	"fmt"
	"math/rand"
)

type SynthKind string

const (
	SynthWhiteFreq  SynthKind = "white-freq"
	SynthWhitePhase SynthKind = "white-phase"
	SynthRandomWalk SynthKind = "random-walk"
	SynthMixture    SynthKind = "mixture"
)

type SynthOptions struct {
	Kind       SynthKind
	N          int
	Tau0       float64
	Sigma      float64
	RWSigma    float64
	Seed       int64
	SigmaPhase float64
	SigmaFreq  float64
}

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
		return synthWhiteFreq(opt, rng), nil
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

func synthMixture(opt SynthOptions, rng *rand.Rand) *Series {
	n := opt.N
	phase := make([]float64, n)
	for i := range phase {
		phase[i] = opt.SigmaPhase * rng.NormFloat64()
	}
	phFreq := make([]float64, n-1)
	for i := 0; i+1 < n; i++ {
		phFreq[i] = (phase[i+1] - phase[i]) / opt.Tau0
	}
	wf := make([]float64, n)
	for i := range wf {
		wf[i] = opt.SigmaFreq * rng.NormFloat64()
	}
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
