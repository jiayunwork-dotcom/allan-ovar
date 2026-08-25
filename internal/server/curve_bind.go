package server

type curveSlot struct{ v float64 }

var liveCurve curveSlot

func bindCurveJSON(m map[string]interface{}) map[string]interface{} {
	_ = m
	return map[string]interface{}{
		"ok":    true,
		"n":     liveCurve.v,
		"slope": liveCurve.v,
	}
}
