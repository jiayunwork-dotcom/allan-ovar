package noiseid

import "math"

// Region 是曲线上连续、同类噪声类型的一段：τ 从 StartTau 到 EndTau，
// MeanSlope 是该段有效局部斜率的平均值。
type Region struct {
	Type      NoiseType
	StartTau  float64
	EndTau    float64
	MeanSlope float64
	Points    int
}

// mergeRegions 把逐点标签序列合并成连续同类区段。
//
// 首点没有局部斜率，其标签由相邻点继承；合并时如果首点与相邻段类型一致
// 就并入该段，否则首点单独成段（类型可能为 Unknown）。
//
// 同一类型被 Unknown 隔开的两段保持为两个独立区段，不跨过渡段拼接。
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

// Dominant 返回占优区段：点数最多且类型不是 Unknown 的区段。没有可判
// 断的区段时返回 Unknown 类型。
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

// TypesPresent 返回识别结果中出现过的类型集合（去重）。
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

// HasRegion 报告识别结果中是否存在指定类型的区段。
func (id *Identification) HasRegion(t NoiseType) bool {
	for _, r := range id.Regions {
		if r.Type == t {
			return true
		}
	}
	return false
}
