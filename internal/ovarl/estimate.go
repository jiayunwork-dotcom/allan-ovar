package ovarl

import "math"

func SampleMean(y []float64) float64 {
	if len(y) == 0 {
		return math.NaN()
	}
	var sum float64
	for _, v := range y {
		sum += v
	}
	return sum / float64(len(y))
}

func SampleStddev(y []float64) float64 {
	if len(y) < 2 {
		return 0
	}
	mean := SampleMean(y)
	var acc float64
	for _, v := range y {
		d := v - mean
		acc += d * d
	}
	return math.Sqrt(acc / float64(len(y)-1))
}

func NaiveSDTau(y []float64, tau0 float64, ms []int) []Point {
	s := SampleStddev(y)
	points := make([]Point, 0, len(ms))
	for _, m := range ms {
		tau := float64(m) * tau0
		sigma := 0.0
		if tau > 0 {
			sigma = s / math.Sqrt(tau)
		}
		points = append(points, Point{
			Tau:   tau,
			M:     m,
			Sigma: sigma,
			Slope: math.NaN(),
		})
	}
	for i := 1; i < len(points); i++ {
		prev := points[i-1]
		cur := &points[i]
		dt := math.Log10(cur.Tau) - math.Log10(prev.Tau)
		ds := math.Log10(cur.Sigma) - math.Log10(prev.Sigma)
		if dt == 0 || cur.Sigma == 0 {
			cur.Slope = math.NaN()
			continue
		}
		cur.Slope = ds / dt
	}
	return points
}

func Rms(y []float64) float64 {
	if len(y) == 0 {
		return 0
	}
	var acc float64
	for _, v := range y {
		acc += v * v
	}
	return math.Sqrt(acc / float64(len(y)))
}

func MeanDeviation(y []float64) float64 {
	if len(y) == 0 {
		return 0
	}
	mean := SampleMean(y)
	var acc float64
	for _, v := range y {
		acc += math.Abs(v - mean)
	}
	return acc / float64(len(y))
}
