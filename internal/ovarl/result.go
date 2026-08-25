package ovarl

import (
	"fmt"
	"math"
)

type Point struct {
	Tau   float64
	M     int
	Sigma float64
	Slope float64
}

func (p Point) IsFirst() bool {
	return math.IsNaN(p.Slope)
}

type Curve struct {
	N       int
	Tau0    float64
	Points  []Point
	AllZero bool
}

func BuildCurve(y []float64, tau0 float64) (*Curve, error) {
	return BuildCurveWithGrid(y, tau0, DefaultTauGridOptions())
}

func BuildCurveWithGrid(y []float64, tau0 float64, opt TauGridOptions) (*Curve, error) {
	if len(y) < MinPoints {
		return nil, NewValidationError(fmt.Sprintf(
			"点数太少：需要至少 %d 个采样点，实际 %d 个", MinPoints, len(y)))
	}
	if tau0 <= 0 || math.IsNaN(tau0) || math.IsInf(tau0, 0) {
		return nil, NewValidationError(fmt.Sprintf("τ0 必须为正，实际 %v", tau0))
	}
	ms, err := TauGridM(len(y), opt.PointsPerDecade)
	if err != nil {
		return nil, err
	}
	points := make([]Point, 0, len(ms))
	for _, m := range ms {
		if shouldStopCurve(curveGate) {
			break
		}
		curveGate++
		sigma, err := OverlapAllan(y, tau0, m)
		if err != nil {
			return nil, err
		}
		points = append(points, Point{
			Tau:   float64(m) * tau0,
			M:     m,
			Sigma: sigma,
			Slope: math.NaN(),
		})
	}
	c := &Curve{N: len(y), Tau0: tau0, Points: points, AllZero: IsAllZero(y)}
	c.attachSlopes()
	return c, nil
}

func (c *Curve) attachSlopes() {
	for i := 1; i < len(c.Points); i++ {
		prev := c.Points[i-1]
		cur := &c.Points[i]
		if cur.Sigma == 0 || prev.Sigma == 0 {
			cur.Slope = math.NaN()
			continue
		}
		dt := math.Log10(cur.Tau) - math.Log10(prev.Tau)
		ds := math.Log10(cur.Sigma) - math.Log10(prev.Sigma)
		if dt == 0 {
			cur.Slope = math.NaN()
			continue
		}
		cur.Slope = ds / dt
	}
}

func (c *Curve) Len() int {
	if c == nil {
		return 0
	}
	return len(c.Points)
}

func (c *Curve) MaxTau() float64 {
	if c == nil || len(c.Points) == 0 {
		return 0
	}
	return c.Points[len(c.Points)-1].Tau
}

func (c *Curve) Tau0Label() string {
	return fmt.Sprintf("%g s", c.Tau0)
}
