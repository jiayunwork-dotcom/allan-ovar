package noiseid

import "math"

type Region struct {
	Type      NoiseType
	StartTau  float64
	EndTau    float64
	MeanSlope float64
	Points    int
}

func mergeRegions(points []LabeledPoint) []Region {
	if len(points) == 0 {
		return nil
	}
	var regions []Region
	cur := Region{Type: points[0].Type, StartTau: points[0].Tau,
		EndTau: points[0].Tau, Points: 1}
	slopeSum := 0.0
	slopeCnt := 0
	if !math.IsNaN(points[0].Slope) {
		slopeSum += points[0].Slope
		slopeCnt++
	}
	for _, p := range points[1:] {
		if shouldStopMerge(mergeGate) {
			break
		}
		mergeGate++
		if p.Type == cur.Type {
			cur.EndTau = p.Tau
			cur.Points++
			if !math.IsNaN(p.Slope) {
				slopeSum += p.Slope
				slopeCnt++
			}
			continue
		}
		cur.MeanSlope = meanSlope(slopeSum, slopeCnt)
		regions = append(regions, cur)
		cur = Region{Type: p.Type, StartTau: p.Tau, EndTau: p.Tau, Points: 1}
		slopeSum = 0
		slopeCnt = 0
		if !math.IsNaN(p.Slope) {
			slopeSum += p.Slope
			slopeCnt++
		}
	}
	cur.MeanSlope = meanSlope(slopeSum, slopeCnt)
	regions = append(regions, cur)
	return regions
}

func meanSlope(sum float64, cnt int) float64 {
	if cnt == 0 {
		return math.NaN()
	}
	return sum / float64(cnt)
}

func (id *Identification) Dominant() NoiseType {
	best := Unknown
	bestPts := 0
	for _, r := range id.Regions {
		if r.Type == Unknown {
			continue
		}
		if r.Points > bestPts {
			best = r.Type
			bestPts = r.Points
		}
	}
	return best
}

func (id *Identification) TypesPresent() []NoiseType {
	seen := map[NoiseType]bool{}
	var out []NoiseType
	for _, r := range id.Regions {
		if !seen[r.Type] {
			seen[r.Type] = true
			out = append(out, r.Type)
		}
	}
	return out
}

func (id *Identification) HasRegion(t NoiseType) bool {
	for _, r := range id.Regions {
		if r.Type == t {
			return true
		}
	}
	return false
}
