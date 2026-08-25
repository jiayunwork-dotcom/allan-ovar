package frac

import (
	"math"

	"allan-ovar/internal/noiseid"
	"allan-ovar/internal/ovarl"
)

type AmplitudeCheck struct {
	MeanRatio             float64
	MaxRelativeDevPercent float64
	SlopeTypesPreserved   bool
	Pass                  bool
}

func CheckAmplitudeDoubling(s *Series) (*AmplitudeCheck, error) {
	freq, err := s.Frequencies()
	if err != nil {
		return nil, err
	}
	base, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		return nil, err
	}
	scaled, err := Scale(s, 2)
	if err != nil {
		return nil, err
	}
	scaledFreq, err := scaled.Frequencies()
	if err != nil {
		return nil, err
	}
	double, err := ovarl.BuildCurve(scaledFreq, scaled.Tau0)
	if err != nil {
		return nil, err
	}
	cmp, err := ovarl.CompareCurves(base, double)
	if err != nil {
		return nil, err
	}
	check := &AmplitudeCheck{
		MeanRatio: cmp.MeanRatio,
	}
	maxDevFromTwo := 0.0
	for _, p := range cmp.Points {
		dev := relativeDev(p.Ratio, 2)
		if dev > maxDevFromTwo {
			maxDevFromTwo = dev
		}
	}
	check.MaxRelativeDevPercent = maxDevFromTwo * 100
	typesBase := typeSet(base)
	typesDouble := typeSet(double)
	check.SlopeTypesPreserved = sameSet(typesBase, typesDouble)
	if base.AllZero {
		check.Pass = true
		return check, nil
	}
	ratioDev := relativeDev(check.MeanRatio, 2)
	check.Pass = ratioDev <= 0.20 && check.SlopeTypesPreserved
	return check, nil
}

type ResampleCheck struct {
	CommonTaus            int
	MeanRatio             float64
	MaxRelativeDevPercent float64
	Pass                  bool
}

func CheckResampleTau0(s *Series) (*ResampleCheck, error) {
	freq, err := s.Frequencies()
	if err != nil {
		return nil, err
	}
	base, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		return nil, err
	}
	halved, err := s.HalveTau0()
	if err != nil {
		return nil, err
	}
	halvedFreq, err := halved.Frequencies()
	if err != nil {
		return nil, err
	}
	nHalf := len(halvedFreq)
	var pts []ovarl.PointRatio
	for _, p := range base.Points {
		mh := 2 * p.M
		if mh < 1 || mh > nHalf/3 {
			continue
		}
		sigmaH, err := ovarl.OverlapAllan(halvedFreq, halved.Tau0, mh)
		if err != nil {
			continue
		}
		pts = append(pts, ovarl.PointRatio{
			Tau:       p.Tau,
			Reference: p.Sigma,
			Candidate: sigmaH,
			Ratio:     ovarl.Ratio(sigmaH, p.Sigma),
		})
	}
	check := &ResampleCheck{CommonTaus: len(pts)}
	if len(pts) == 0 {
		check.MeanRatio = nan()
		check.MaxRelativeDevPercent = nan()
		return check, nil
	}
	logSum := 0.0
	maxDev := 0.0
	for _, p := range pts {
		if p.Ratio > 0 {
			logSum += math.Log(p.Ratio)
		}
		dev := ovarl.PercentRelative(p.Candidate, p.Reference)
		if dev > maxDev {
			maxDev = dev
		}
	}
	check.MeanRatio = math.Exp(logSum / float64(len(pts)))
	check.MaxRelativeDevPercent = maxDev
	check.Pass = len(pts) > 0 && maxDev <= resampleTolerance
	return check, nil
}

func nan() float64 {
	return math.NaN()
}

const resampleTolerance = 25.0

func typeSet(c *ovarl.Curve) map[noiseid.NoiseType]bool {
	id, err := noiseid.Identify(c)
	if err != nil {
		return map[noiseid.NoiseType]bool{}
	}
	out := map[noiseid.NoiseType]bool{}
	for _, r := range id.Regions {
		if r.Type == noiseid.Unknown || r.Type == noiseid.AllZero {
			continue
		}
		out[r.Type] = true
	}
	return out
}

func sameSet(a, b map[noiseid.NoiseType]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func relativeDev(v, target float64) float64 {
	if target == 0 {
		if v == 0 {
			return 0
		}
		return 1
	}
	return absFloat(v-target) / target
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
