package noiseid_test

import (
	"math"
	"testing"

	"allan-ovar/internal/frac"
	"allan-ovar/internal/noiseid"
	"allan-ovar/internal/ovarl"
)

func TestClassifySlopeRanges(t *testing.T) {
	cases := []struct {
		slope float64
		want  noiseid.NoiseType
	}{
		{-1.0, noiseid.WhitePhase},
		{-1.2, noiseid.WhitePhase},
		{-0.75, noiseid.WhiteFreq},
		{-0.5, noiseid.WhiteFreq},
		{-0.3, noiseid.WhiteFreq},
		{0.25, noiseid.RandomWalk},
		{0.5, noiseid.RandomWalk},
		{0.75, noiseid.RandomWalk},
		{-0.2, noiseid.Unknown},
		{0.1, noiseid.Unknown},
		{-1.4, noiseid.Unknown},
		{1.0, noiseid.Unknown},
		{math.NaN(), noiseid.Unknown},
	}
	for _, tc := range cases {
		if got := noiseid.ClassifySlope(tc.slope); got != tc.want {
			t.Errorf("noiseid.ClassifySlope(%v) = %v, want %v", tc.slope, got, tc.want)
		}
	}
}

func buildCurveWithSlopes(t *testing.T, taus, sigmas []float64) *ovarl.Curve {
	t.Helper()
	c := &ovarl.Curve{N: len(taus) * 10, Tau0: 1.0}
	for i := range taus {
		slope := math.NaN()
		if i > 0 {
			dt := math.Log10(taus[i]) - math.Log10(taus[i-1])
			ds := math.Log10(sigmas[i]) - math.Log10(sigmas[i-1])
			slope = ds / dt
		}
		c.Points = append(c.Points, ovarl.Point{
			Tau: taus[i], M: i + 1, Sigma: sigmas[i], Slope: slope,
		})
	}
	return c
}

func TestIdentifyRegions(t *testing.T) {
	taus := []float64{1, 2, 4, 8, 16, 32, 64, 128, 256, 512}
	sigmas := []float64{
		1e-6,
		5e-7,
		2.5e-7,
		1.25e-7,
		8.838834765e-8,
		6.25e-8,
		4.419417382e-8,
		6.25e-8,
		8.838834765e-8,
		1.25e-7,
	}
	c := buildCurveWithSlopes(t, taus, sigmas)
	id, err := noiseid.Identify(c)
	if err != nil {
		t.Fatalf("noiseid.Identify: %v", err)
	}
	if id.TooShort {
		t.Fatal("TooShort = true, want false for a 10-point curve")
	}
	types := id.TypesPresent()
	has := func(w noiseid.NoiseType) bool {
		for _, x := range types {
			if x == w {
				return true
			}
		}
		return false
	}
	if !has(noiseid.WhitePhase) {
		t.Errorf("types = %v, want WhitePhase present", types)
	}
	if !has(noiseid.WhiteFreq) {
		t.Errorf("types = %v, want WhiteFreq present", types)
	}
	if !has(noiseid.RandomWalk) {
		t.Errorf("types = %v, want RandomWalk present", types)
	}
}

func TestIdentifyTooShortUnknown(t *testing.T) {
	y := make([]float64, 8)
	for i := range y {
		y[i] = 1e-11 * float64(i+1)
	}
	c, err := ovarl.BuildCurve(y, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve: %v", err)
	}
	id, err := noiseid.Identify(c)
	if err != nil {
		t.Fatalf("noiseid.Identify: %v", err)
	}
	if !id.TooShort {
		t.Fatal("TooShort = false, want true for an 8-point record")
	}
	if dom := id.Dominant(); dom != noiseid.Unknown {
		t.Errorf("Dominant = %v, want noiseid.Unknown for too-short record", dom)
	}
}

func TestIdentifyAllZero(t *testing.T) {
	y := make([]float64, 256)
	c, err := ovarl.BuildCurve(y, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve: %v", err)
	}
	id, err := noiseid.Identify(c)
	if err != nil {
		t.Fatalf("noiseid.Identify: %v", err)
	}
	if !id.HasRegion(noiseid.AllZero) {
		t.Errorf("regions = %v, want an AllZero region", id.Regions)
	}
}

func TestIdentifySlopeRegionsMatchAllan(t *testing.T) {
	s, err := frac.Synthesize(frac.SynthOptions{
		Kind:       frac.SynthMixture,
		N:          65536,
		Tau0:       1,
		SigmaPhase: 1e-6,
		SigmaFreq:  1e-10,
		RWSigma:    1e-11,
		Seed:       42,
	})
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}
	freq, err := s.Frequencies()
	if err != nil {
		t.Fatalf("Frequencies: %v", err)
	}
	c, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		t.Fatalf("BuildCurve: %v", err)
	}
	id, err := noiseid.Identify(c)
	if err != nil {
		t.Fatalf("noiseid.Identify: %v", err)
	}
	if id.TooShort {
		t.Fatal("TooShort = true, want a full identification")
	}
	types := id.TypesPresent()
	if !id.HasRegion(noiseid.WhitePhase) {
		t.Errorf("no WhitePhase region in %v, want one (short-tau phase noise)", types)
	}
	if !id.HasRegion(noiseid.RandomWalk) {
		t.Errorf("no RandomWalk region in %v, want one (long-tau random walk)", types)
	}
	if len(types) < 2 {
		t.Errorf("only one class %v, want at least two distinct slope regions", types)
	}
}
