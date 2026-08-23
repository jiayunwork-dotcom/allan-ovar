package noiseid_test

import (
	"math"
	"testing"

	"allan-ovar/internal/frac"
	"allan-ovar/internal/noiseid"
	"allan-ovar/internal/ovarl"
)

// TestClassifySlopeRanges checks the pinned slope intervals: -1 goes to
// white phase, -1/2 to white frequency, +1/2 to random walk, and slopes in
// the gaps or NaN go to unknown.
func TestClassifySlopeRanges(t *testing.T) {
	cases := []struct {
		slope float64
		want  noiseid.NoiseType
	}{
		{-1.0, noiseid.WhitePhase},
		{-1.2, noiseid.WhitePhase},
		{-0.75, noiseid.WhiteFreq}, // boundary belongs to the flatter side
		{-0.5, noiseid.WhiteFreq},
		{-0.3, noiseid.WhiteFreq},
		{0.25, noiseid.RandomWalk},
		{0.5, noiseid.RandomWalk},
		{0.75, noiseid.RandomWalk},
		{-0.2, noiseid.Unknown}, // gap between white freq and random walk
		{0.1, noiseid.Unknown},
		{-1.4, noiseid.Unknown}, // too steep for white phase
		{1.0, noiseid.Unknown},
		{math.NaN(), noiseid.Unknown},
	}
	for _, tc := range cases {
		if got := noiseid.ClassifySlope(tc.slope); got != tc.want {
			t.Errorf("noiseid.ClassifySlope(%v) = %v, want %v", tc.slope, got, tc.want)
		}
	}
}

// buildCurveWithSlopes constructs a synthetic curve from tau/sigma values
// so region merging can be tested without random noise. Slopes are derived
// from adjacent log-log points the same way ovarl does it.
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

// TestIdentifyRegions checks that consecutive points of the same class
// merge into one region and that different classes stay separate.
//
// The synthetic curve has three known stretches: slope -1 for tau in
// [1,8], slope -1/2 for tau in [8,64], and slope +1/2 for tau in
// [64,512].
func TestIdentifyRegions(t *testing.T) {
	taus := []float64{1, 2, 4, 8, 16, 32, 64, 128, 256, 512}
	sigmas := []float64{
		1e-6,          // tau=1
		5e-7,          // tau=2
		2.5e-7,        // tau=4
		1.25e-7,       // tau=8
		8.838834765e-8, // tau=16
		6.25e-8,       // tau=32
		4.419417382e-8, // tau=64
		6.25e-8,       // tau=128
		8.838834765e-8, // tau=256
		1.25e-7,       // tau=512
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

// TestIdentifyTooShortUnknown checks that a too-short record reports
// unknown instead of forcing some noise type.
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

// TestIdentifyAllZero checks that an all-zero sequence is labeled AllZero
// rather than a fabricated noise class.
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

// TestIdentifySlopeRegionsMatchAllan is the hard case: a mixture of white
// phase, white frequency and random walk frequency must be identified into
// distinct slope regions. Replacing the true overlapping Allan curve with a
// naive s/sqrt(tau) produces a constant -1/2 slope everywhere, so every
// region would come back as white frequency and this test fails.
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
	// The whole curve must not collapse to a single class.
	if len(types) < 2 {
		t.Errorf("only one class %v, want at least two distinct slope regions", types)
	}
}
