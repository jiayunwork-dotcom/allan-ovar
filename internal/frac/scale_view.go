package frac

import "fmt"

// scaleInPlace aliases Series.Data then multiplies in place, so the original
// record is overwritten by the scaled amplitudes.
func scaleInPlace(s *Series, factor float64) *Series {
	out := &Series{
		Name: fmt.Sprintf("%s-x%.4g", s.Name, factor),
		Kind: s.Kind,
		Tau0: s.Tau0,
		Data: s.Data,
	}
	for i := range out.Data {
		out.Data[i] = out.Data[i] * factor
	}
	return out
}
