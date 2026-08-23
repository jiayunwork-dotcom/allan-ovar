package ovarl

import (
	"math"
	"math/rand"
	"testing"
)

// fixedWhiteFreq returns a deterministic white-frequency sequence.
func fixedWhiteFreq(n int, sigma float64, seed int64) []float64 {
	rng := rand.New(rand.NewSource(seed))
	y := make([]float64, n)
	for i := range y {
		y[i] = sigma * rng.NormFloat64()
	}
	return y
}

// TestOverlapAllanRejectsBadInputs covers the mandatory failure paths:
// too few points, non-positive tau0, m < 1, and tau exceeding T/3. Each
// invalid input must yield an error rather than a silent number.
func TestOverlapAllanRejectsBadInputs(t *testing.T) {
	three := []float64{1e-11, -2e-11, 3e-11}
	five := []float64{1e-11, -2e-11, 3e-11, -4e-11, 5e-11}
	cases := []struct {
		name string
		y    []float64
		tau0 float64
		m    int
	}{
		{name: "three points only", y: three, tau0: 1.0, m: 1},
		{name: "tau0 zero", y: five, tau0: 0, m: 1},
		{name: "tau0 negative", y: five, tau0: -1, m: 1},
		{name: "m less than one", y: five, tau0: 1.0, m: 0},
		{name: "tau beyond T/3", y: five, tau0: 1.0, m: 2},
		{name: "tau full length", y: five, tau0: 1.0, m: 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := OverlapAllan(tc.y, tc.tau0, tc.m)
			if err == nil {
				t.Fatalf("OverlapAllan(%s) = nil error, want validation error", tc.name)
			}
			if !IsValidationError(err) {
				t.Fatalf("OverlapAllan(%s) error = %v, want *ValidationError", tc.name, err)
			}
		})
	}
}

// TestOverlapAllanWhiteFrequencySlope checks the log-log slope of a white
// frequency sequence is close to -1/2 over most of the tau range.
func TestOverlapAllanWhiteFrequencySlope(t *testing.T) {
	y := fixedWhiteFreq(8192, 1e-11, 7)
	c, err := BuildCurve(y, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve: %v", err)
	}
	// Ignore the two extremes (first point has no slope, last tau noisy).
	slopes := make([]float64, 0, len(c.Points))
	for _, p := range c.Points {
		if !math.IsNaN(p.Slope) {
			slopes = append(slopes, p.Slope)
		}
	}
	if len(slopes) < 5 {
		t.Fatalf("only %d slopes, want at least 5", len(slopes))
	}
	var sum float64
	for _, s := range slopes[1 : len(slopes)-1] {
		sum += s
	}
	mean := sum / float64(len(slopes)-2)
	if math.Abs(mean+0.5) > 0.15 {
		t.Errorf("mean log-log slope = %.3f, want about -0.5 (white frequency)", mean)
	}
}

// TestOverlapAllanAmplitudeDoubling checks the cross rule: doubling the
// white-frequency amplitude shifts the whole sigma curve up by a factor of
// about 2 while the slope stays unchanged.
func TestOverlapAllanAmplitudeDoubling(t *testing.T) {
	base := fixedWhiteFreq(4096, 1e-11, 3)
	double := make([]float64, len(base))
	for i, v := range base {
		double[i] = 2 * v
	}
	cb, err := BuildCurve(base, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve base: %v", err)
	}
	cd, err := BuildCurve(double, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve double: %v", err)
	}
	common := 0
	maxDev := 0.0
	for i := range cb.Points {
		if cb.Points[i].M != cd.Points[i].M {
			continue
		}
		ratio := Ratio(cd.Points[i].Sigma, cb.Points[i].Sigma)
		common++
		if math.Abs(ratio-2) > maxDev {
			maxDev = math.Abs(ratio - 2)
		}
	}
	if common == 0 {
		t.Fatal("no common tau points between base and doubled curves")
	}
	if maxDev > 0.01 {
		t.Errorf("max deviation of sigma ratio from 2 = %.4g, want <= 0.01", maxDev)
	}
}

// TestOverlapAllanZeroSeries checks that an all-zero sequence yields
// sigma = 0 on every tau point instead of a fabricated number.
func TestOverlapAllanZeroSeries(t *testing.T) {
	y := make([]float64, 64)
	c, err := BuildCurve(y, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve: %v", err)
	}
	if !c.AllZero {
		t.Error("AllZero = false for all-zero input, want true")
	}
	for i, p := range c.Points {
		if p.Sigma != 0 {
			t.Errorf("point %d (tau=%v): sigma = %v, want 0", i, p.Tau, p.Sigma)
		}
	}
}

// TestOverlapAllanPhaseInput checks that phase (clock offset) input is
// converted to fractional frequency and yields a white-phase slope near -1.
func TestOverlapAllanPhaseInput(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	n := 8192
	x := make([]float64, n)
	for i := range x {
		x[i] = 1e-9 * rng.NormFloat64()
	}
	// Convert phase to frequency in-place the same way frac does.
	y := make([]float64, n-1)
	for i := 0; i+1 < n; i++ {
		y[i] = (x[i+1] - x[i]) / 1.0
	}
	c, err := BuildCurve(y, 1.0)
	if err != nil {
		t.Fatalf("BuildCurve: %v", err)
	}
	var sum float64
	cnt := 0
	for _, p := range c.Points {
		if math.IsNaN(p.Slope) {
			continue
		}
		sum += p.Slope
		cnt++
	}
	if cnt == 0 {
		t.Fatal("no slopes available")
	}
	mean := sum / float64(cnt)
	if math.Abs(mean+1) > 0.2 {
		t.Errorf("mean slope = %.3f, want about -1 (white phase)", mean)
	}
}

// TestTauGridDecade checks the decade grid properties: ascending, includes
// m=1, never exceeds N/3, and repeats no value.
func TestTauGridDecade(t *testing.T) {
	for _, n := range []int{4, 10, 100, 4096} {
		ms, err := TauGridM(n, 8)
		if err != nil {
			t.Fatalf("TauGridM(%d): %v", n, err)
		}
		if len(ms) == 0 {
			t.Fatalf("TauGridM(%d) empty", n)
		}
		if ms[0] != 1 {
			t.Errorf("TauGridM(%d) first = %d, want 1", n, ms[0])
		}
		maxAllowed := n / 3
		seen := map[int]bool{}
		for i, m := range ms {
			if m < 1 {
				t.Errorf("TauGridM(%d) has m=%d < 1", n, m)
			}
			if m > maxAllowed {
				t.Errorf("TauGridM(%d) has m=%d > N/3=%d", n, m, maxAllowed)
			}
			if seen[m] {
				t.Errorf("TauGridM(%d) duplicates m=%d", n, m)
			}
			seen[m] = true
			if i > 0 && ms[i] <= ms[i-1] {
				t.Errorf("TauGridM(%d) not ascending at %d", n, i)
			}
		}
	}
}

// TestOverlapAllanNonOverlapReference verifies the non-overlapping estimator
// is a legitimate (smaller-sample) reference: it returns a non-negative
// number for valid input and exactly zero for an all-zero sequence.
func TestOverlapAllanNonOverlapReference(t *testing.T) {
	y := fixedWhiteFreq(512, 1e-11, 5)
	for _, m := range []int{1, 2, 4, 8} {
		sigma, err := NonOverlapAllan(y, 1.0, m)
		if err != nil {
			t.Fatalf("NonOverlapAllan(m=%d): %v", m, err)
		}
		if sigma < 0 {
			t.Errorf("NonOverlapAllan(m=%d) = %v, want >= 0", m, sigma)
		}
	}
	zero := make([]float64, 128)
	sz, err := NonOverlapAllan(zero, 1.0, 4)
	if err != nil {
		t.Fatalf("NonOverlapAllan zero: %v", err)
	}
	if sz != 0 {
		t.Errorf("NonOverlapAllan(zero) = %v, want 0", sz)
	}
	// The overlap curve must NOT be the naive s/sqrt(tau). White phase data
	// has sigma(tau) ~ 1/tau, while s/sqrt(tau) ~ 1/sqrt(tau), so the two
	// diverge strongly at long tau.
	x := make([]float64, 8192)
	rng := rand.New(rand.NewSource(13))
	for i := range x {
		x[i] = 1e-9 * rng.NormFloat64()
	}
	ph := make([]float64, len(x)-1)
	for i := 0; i+1 < len(x); i++ {
		ph[i] = (x[i+1] - x[i]) / 1.0
	}
	ms, err := TauGridM(len(ph), 8)
	if err != nil {
		t.Fatalf("TauGridM: %v", err)
	}
	mmax := ms[len(ms)-1]
	ov, err := OverlapAllan(ph, 1.0, mmax)
	if err != nil {
		t.Fatalf("OverlapAllan(m=%d): %v", mmax, err)
	}
	if ov >= sForM(ph, mmax) {
		t.Errorf("overlap sigma(%d) = %v >= naive s/sqrt(tau) = %v, want overlap to drop as 1/tau",
			mmax, ov, sForM(ph, mmax))
	}
}

// sForM returns the naive s/sqrt(tau) value at tau = m*tau0.
func sForM(y []float64, m int) float64 {
	return SampleStddev(y) / math.Sqrt(float64(m))
}
