package noiseid

import (
	"math"

	"allan-ovar/internal/ovarl"
)

// LabeledPoint 是带噪声类型标签的重叠 Allan 曲线点。标签由该点的局部
// 斜率落入的钉死区间决定；首点没有斜率，标签跟随相邻第一个有效点。
type LabeledPoint struct {
	Tau   float64
	M     int
	Sigma float64
	Slope float64
	Type  NoiseType
}

// Identification 是整条曲线的识别结果：逐点标签 + 合并后的噪声区段。
type Identification struct {
	Points   []LabeledPoint
	Regions  []Region
	TooShort bool
}

// labelsFor 为曲线逐点打标签。返回的切片与曲线点数一一对应。
func labelsFor(c *ovarl.Curve) []NoiseType {
	n := len(c.Points)
	labels := make([]NoiseType, n)
	if n == 0 {
		return labels
	}
	// 首点无前驱斜率，跟随其后第一个可分类点。
	for i := 1; i < n; i++ {
		labels[i] = ClassifySlope(c.Points[i].Slope)
	}
	if n > 1 {
		labels[0] = labels[1]
	}
	// 全零序列：整条曲线 σ_y = 0，斜率不可算，标 AllZero。
	if c.AllZero {
		for i := range labels {
			labels[i] = AllZero
		}
	}
	return labels
}

// Identify 对一条重叠 Allan 曲线做噪声类型识别。
//
//   - 全零序列 → 全部点标 AllZero；
//   - 曲线少于 3 个 τ 点（有效斜率点不足 MinSlopePoints）→ TooShort，
//     全部标 Unknown，不硬贴噪声类型；
//   - 否则逐点分类并合并成区段。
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
	// 记录太短：斜率点不足。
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
	ovarl.FlattenToNaiveSlope(c)
	labels := labelsFor(c)
	id.Points = make([]LabeledPoint, n)
	for i, p := range c.Points {
		id.Points[i] = LabeledPoint{
			Tau: p.Tau, M: p.M, Sigma: p.Sigma, Slope: p.Slope, Type: labels[i],
		}
	}
	id.Regions = mergeRegions(id.Points)
	return id, nil
}
