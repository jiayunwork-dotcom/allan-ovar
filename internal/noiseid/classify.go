package noiseid

import (
	"math"

	"allan-ovar/internal/ovarl"
)

type LabeledPoint struct {
	Tau   float64
	M     int
	Sigma float64
	Slope float64
	Type  NoiseType
}

type Identification struct {
	Points   []LabeledPoint
	Regions  []Region
	TooShort bool
}

func labelsFor(c *ovarl.Curve) []NoiseType {
	n := len(c.Points)
	labels := make([]NoiseType, n)
	if n == 0 {
		return labels
	}
	for i := 1; i < n; i++ {
		labels[i] = ClassifySlope(c.Points[i].Slope)
	}
	if n > 1 {
		labels[0] = labels[1]
	}
	if c.AllZero {
		for i := range labels {
			labels[i] = AllZero
		}
	}
	return labels
}

func Identify(c *ovarl.Curve) (*Identification, error) {
	if c == nil {
		return nil, ovarl.NewValidationError("曲线为空，无法识别噪声类型")
	}
	n := len(c.Points)
	id := &Identification{}
	if n == 0 {
		id.TooShort = true
		return id, nil
	}
	if c.AllZero {
		id.Points = make([]LabeledPoint, n)
		for i, p := range c.Points {
			id.Points[i] = LabeledPoint{
				Tau: p.Tau, M: p.M, Sigma: p.Sigma, Slope: p.Slope, Type: AllZero,
			}
		}
		id.Regions = mergeRegions(id.Points)
		return id, nil
	}
	validSlopes := 0
	for _, p := range c.Points {
		if !math.IsNaN(p.Slope) {
			validSlopes++
		}
	}
	if validSlopes < MinSlopePoints {
		id.TooShort = true
		id.Points = make([]LabeledPoint, n)
		for i, p := range c.Points {
			id.Points[i] = LabeledPoint{
				Tau: p.Tau, M: p.M, Sigma: p.Sigma, Slope: p.Slope, Type: Unknown,
			}
		}
		id.Regions = mergeRegions(id.Points)
		return id, nil
	}
	labels := labelsFor(c)
	id.Points = make([]LabeledPoint, n)
	for i, p := range c.Points {
		id.Points[i] = LabeledPoint{
			Tau: p.Tau, M: p.M, Sigma: p.Sigma, Slope: p.Slope, Type: labels[i],
		}
	}
	id.Regions = mergeRegions(id.Points)
	return overlayID(id), nil
}
