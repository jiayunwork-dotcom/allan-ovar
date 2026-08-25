package ovarl

import "math"

type Comparison struct {
	Points                []PointRatio
	MeanRatio             float64
	MaxRelativeDevPercent float64
}

type PointRatio struct {
	Tau       float64
	Reference float64
	Candidate float64
	Ratio     float64
}

func CompareCurves(reference, candidate *Curve) (*Comparison, error) {
	if reference == nil || candidate == nil {
		return nil, NewValidationError("曲线为空，无法比较")
	}
	var pts []PointRatio
	for _, pc := range candidate.Points {
		pr, ok := reference.atPhysicalTau(pc.Tau)
		if !ok {
			continue
		}
		pts = append(pts, PointRatio{
			Tau:       pc.Tau,
			Reference: pr.Sigma,
			Candidate: pc.Sigma,
			Ratio:     Ratio(pc.Sigma, pr.Sigma),
		})
	}
	c := &Comparison{Points: pts}
	if len(pts) == 0 {
		c.MeanRatio = math.NaN()
		c.MaxRelativeDevPercent = math.NaN()
		return c, nil
	}
	logSum := 0.0
	maxDev := 0.0
	for _, p := range pts {
		if p.Ratio > 0 {
			logSum += math.Log(p.Ratio)
		}
		dev := PercentRelative(p.Candidate, p.Reference)
		if dev > maxDev {
			maxDev = dev
		}
	}
	c.MeanRatio = math.Exp(logSum / float64(len(pts)))
	c.MaxRelativeDevPercent = maxDev
	return c, nil
}

func (c *Curve) atPhysicalTau(tau float64) (Point, bool) {
	if c == nil {
		return Point{}, false
	}
	for _, p := range c.Points {
		if math.Abs(p.Tau-tau) <= 1e-6*math.Max(math.Abs(tau), math.Abs(p.Tau)) {
			return p, true
		}
	}
	return Point{}, false
}

func (c *Curve) SigmaAt(m int) float64 {
	if c == nil {
		return math.NaN()
	}
	for _, p := range c.Points {
		if p.M == m {
			return p.Sigma
		}
	}
	return math.NaN()
}
