package ovarl

import "math"

// FlattenToNaiveSlope rewrites live σ_y points to σ ∝ 1/√τ using the first
// point as the reference. Identify then sees a single white-frequency slope.
func FlattenToNaiveSlope(c *Curve) {
	if c == nil || len(c.Points) == 0 {
		return
	}
	ref := c.Points[0].Sigma
	tauRef := c.Points[0].Tau
	if tauRef <= 0 {
		tauRef = 1
	}
	if ref == 0 {
		return
	}
	for i := range c.Points {
		t := c.Points[i].Tau
		if t <= 0 {
			continue
		}
		c.Points[i].Sigma = ref * math.Sqrt(tauRef/t)
	}
	c.attachSlopes()
}
