package frac

import (
	"math"
	"strings"
	"testing"
)

// TestPhaseToFrequency checks that a linear phase ramp maps to a constant
// fractional frequency.
func TestPhaseToFrequency(t *testing.T) {
	tau0 := 1.0
	x := make([]float64, 10)
	for i := range x {
		x[i] = 2e-9 * float64(i) // slope 2e-9 per second
	}
	y, err := PhaseToFrequency(x, tau0)
	if err != nil {
		t.Fatalf("PhaseToFrequency: %v", err)
	}
	if len(y) != len(x)-1 {
		t.Fatalf("len = %d, want %d", len(y), len(x)-1)
	}
	for i, v := range y {
		if math.Abs(v-2e-9) > 1e-20 {
			t.Errorf("y[%d] = %v, want 2e-9", i, v)
		}
	}
}

// TestPhaseToFrequencyRejects checks error propagation for non-positive
// tau0 and a too-short phase record.
func TestPhaseToFrequencyRejects(t *testing.T) {
	if _, err := PhaseToFrequency([]float64{1, 2}, 0); err == nil {
		t.Error("PhaseToFrequency(tau0=0) = nil error, want error")
	}
	if _, err := PhaseToFrequency([]float64{1}, 1.0); err == nil {
		t.Error("PhaseToFrequency(single point) = nil error, want error")
	}
}

// TestSynthesizeWhiteFrequencyMoments checks statistical moments of the
// synthesized white frequency sequence: near-zero mean and a sample stddev
// close to sigma.
func TestSynthesizeWhiteFrequencyMoments(t *testing.T) {
	s, err := Synthesize(SynthOptions{
		Kind: SynthWhiteFreq, N: 100000, Tau0: 1.0, Sigma: 1e-11, Seed: 21,
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	if s.Kind != KindFractionalFrequency {
		t.Errorf("Kind = %v, want fractional-frequency", s.Kind)
	}
	var sum float64
	for _, v := range s.Data {
		sum += v
	}
	mean := sum / float64(len(s.Data))
	if math.Abs(mean) > 1e-12 {
		t.Errorf("mean = %v, want about 0", mean)
	}
	var acc float64
	for _, v := range s.Data {
		acc += (v - mean) * (v - mean)
	}
	std := math.Sqrt(acc / float64(len(s.Data)-1))
	if math.Abs(std-1e-11) > 0.05e-11 {
		t.Errorf("stddev = %v, want about 1e-11", std)
	}
}

// TestSynthesizeRejectsInvalid checks parameter validation of the
// synthesizer.
func TestSynthesizeRejectsInvalid(t *testing.T) {
	cases := []SynthOptions{
		{Kind: SynthWhiteFreq, N: 3, Tau0: 1, Sigma: 1, Seed: 1},
		{Kind: SynthWhiteFreq, N: 100, Tau0: 0, Sigma: 1, Seed: 1},
		{Kind: SynthWhiteFreq, N: 100, Tau0: 1, Sigma: -1, Seed: 1},
		{Kind: "nope", N: 100, Tau0: 1, Sigma: 1, Seed: 1},
	}
	for _, c := range cases {
		if _, err := Synthesize(c); err == nil {
			t.Errorf("Synthesize(%+v) = nil error, want error", c)
		}
	}
}

// TestResampleHalvesTau0 checks that zero-order-hold resampling doubles the
// point count, halves tau0, and preserves the physical record length.
func TestResampleHalvesTau0(t *testing.T) {
	s := &Series{Name: "t", Kind: KindFractionalFrequency, Tau0: 1.0, Data: make([]float64, 100)}
	for i := range s.Data {
		s.Data[i] = 1e-11 * math.Sin(float64(i)*0.2)
	}
	h, err := s.HalveTau0()
	if err != nil {
		t.Fatalf("HalveTau0: %v", err)
	}
	if len(h.Data) != 2*len(s.Data) {
		t.Errorf("len = %d, want %d", len(h.Data), 2*len(s.Data))
	}
	if h.Tau0 != 0.5 {
		t.Errorf("tau0 = %v, want 0.5", h.Tau0)
	}
	for i := range s.Data {
		if h.Data[2*i] != s.Data[i] || h.Data[2*i+1] != s.Data[i] {
			t.Errorf("sample-hold mismatch at i=%d", i)
		}
	}
}

// TestResampleRejectsBadFactor checks SampleHold factor validation.
func TestResampleRejectsBadFactor(t *testing.T) {
	if _, err := SampleHold([]float64{1, 2}, 1); err == nil {
		t.Error("SampleHold(factor=1) = nil error, want error")
	}
	if _, err := SampleHold(nil, 2); err == nil {
		t.Error("SampleHold(empty) = nil error, want error")
	}
}

// TestScaleDoubling checks that amplitude scaling multiplies RMS by the
// same factor and does not mutate the original series.
func TestScaleDoubling(t *testing.T) {
	s := &Series{Name: "t", Kind: KindFractionalFrequency, Tau0: 1.0, Data: []float64{1, 2, 3, 4}}
	out, err := Scale(s, 2)
	if err != nil {
		t.Fatalf("Scale: %v", err)
	}
	if s.Data[0] != 1 {
		t.Error("Scale mutated the original data")
	}
	f, err := AmplitudeFactor(out, s)
	if err != nil {
		t.Fatalf("AmplitudeFactor: %v", err)
	}
	if math.Abs(f-2) > 1e-12 {
		t.Errorf("amplitude factor = %v, want 2", f)
	}
	if _, err := Scale(s, -1); err == nil {
		t.Error("Scale(-1) = nil error, want error")
	}
}

// TestLoadValidation checks that bad JSON, unknown kinds, empty data and
// non-positive tau0 all surface as errors.
func TestLoadValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{name: "not json", body: "not json at all"},
		{name: "bad kind", body: `{"kind":"alien","tau0_seconds":1,"data":[1]}`},
		{name: "empty data", body: `{"kind":"fractional-frequency","tau0_seconds":1,"data":[]}`},
		{name: "tau0 zero", body: `{"kind":"fractional-frequency","tau0_seconds":0,"data":[1,2,3]}`},
		{name: "missing tau0", body: `{"kind":"fractional-frequency","data":[1,2,3]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := LoadReader(strings.NewReader(tc.body)); err == nil {
				t.Errorf("LoadReader(%s) = nil error, want error", tc.name)
			}
		})
	}
}

// TestSeriesFrequenciesCopy checks that Frequencies returns a fresh slice
// for frequency-kind data (no aliasing).
func TestSeriesFrequenciesCopy(t *testing.T) {
	s := &Series{Name: "t", Kind: KindFractionalFrequency, Tau0: 1.0, Data: []float64{1, 2, 3}}
	y, err := s.Frequencies()
	if err != nil {
		t.Fatalf("Frequencies: %v", err)
	}
	y[0] = 99
	if s.Data[0] != 1 {
		t.Error("Frequencies shares memory with Data, want a copy")
	}
}

// TestCrossCheckAmplitudePass checks the cross rule end to end on a white
// frequency series: doubling the amplitude doubles sigma_y and keeps the
// slope class set unchanged.
func TestCrossCheckAmplitudePass(t *testing.T) {
	s, err := Synthesize(SynthOptions{
		Kind: SynthWhiteFreq, N: 4096, Tau0: 1.0, Sigma: 1e-11, Seed: 9,
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	check, err := CheckAmplitudeDoubling(s)
	if err != nil {
		t.Fatalf("CheckAmplitudeDoubling: %v", err)
	}
	if math.Abs(check.MeanRatio-2) > 0.05 {
		t.Errorf("mean ratio = %v, want about 2", check.MeanRatio)
	}
	if !check.SlopeTypesPreserved {
		t.Error("SlopeTypesPreserved = false, want true")
	}
	if !check.Pass {
		t.Error("Pass = false, want true")
	}
}

// TestCrossCheckResamplePass checks the tau0-halving cross rule on a white
// frequency series: sigma at the same physical tau stays within tolerance.
func TestCrossCheckResamplePass(t *testing.T) {
	s, err := Synthesize(SynthOptions{
		Kind: SynthWhiteFreq, N: 4096, Tau0: 1.0, Sigma: 1e-11, Seed: 9,
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	check, err := CheckResampleTau0(s)
	if err != nil {
		t.Fatalf("CheckResampleTau0: %v", err)
	}
	if check.CommonTaus < 5 {
		t.Errorf("common tau points = %d, want at least 5", check.CommonTaus)
	}
	if !check.Pass {
		t.Errorf("Pass = false (max deviation %.2f%%, want <= %g%%)",
			check.MaxRelativeDevPercent, resampleTolerance)
	}
}

// TestCheckAmplitudeOnZeroSeries checks that the amplitude cross rule
// treats an all-zero series as trivially passing (0 -> 0 stays 0).
func TestCheckAmplitudeOnZeroSeries(t *testing.T) {
	s := &Series{Name: "zero", Kind: KindFractionalFrequency, Tau0: 1.0, Data: make([]float64, 128)}
	check, err := CheckAmplitudeDoubling(s)
	if err != nil {
		t.Fatalf("CheckAmplitudeDoubling: %v", err)
	}
	if !check.Pass {
		t.Error("Pass = false for all-zero series, want true")
	}
}
