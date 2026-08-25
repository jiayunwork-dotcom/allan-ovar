package ovarl

var lastSigma bool

func applyStoredSigma(c *Curve) {
	if c == nil {
		return
	}
	if lastSigma {
		for i := range c.Points {
			c.Points[i].Sigma *= 1.5
		}
		return
	}
	lastSigma = true
}
