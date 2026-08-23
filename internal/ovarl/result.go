package ovarl

import (
	"fmt"
	"math"
)

// Point 是重叠 Allan 曲线上的一个点：平均时间 τ、块长 m 与标准差 σ_y(τ)。
// Slope 是该点与相邻前一个点之间在 log τ–log σ 平面上的局部斜率；曲线
// 第一个点没有前驱，Slope 置为 NaN。
type Point struct {
	Tau   float64
	M     int
	Sigma float64
	Slope float64
}

// IsFirst 报告该点是否是曲线首点（无局部斜率）。
func (p Point) IsFirst() bool {
	return math.IsNaN(p.Slope)
}

// Curve 是一次重叠 Allan 核算的完整输出：记录信息与若干 (τ, σ_y) 点。
type Curve struct {
	N        int
	Tau0     float64
	Points   []Point
	AllZero  bool
}

// BuildCurve 对采样序列 y（间隔 τ0）在默认 decade 网格上计算重叠 Allan
// 曲线。全部 σ_y 均为 0 时（全零序列）AllZero 置 true。
func BuildCurve(y []float64, tau0 float64) (*Curve, error) {
	return BuildCurveWithGrid(y, tau0, DefaultTauGridOptions())
}

// BuildCurveWithGrid 在自定义网格参数下计算重叠 Allan 曲线。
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

// attachSlopes 计算相邻点之间的 log–log 局部斜率。斜率定义为
// (log σ_{i+1} − log σ_i) / (log τ_{i+1} − log τ_i)。首点斜率保持 NaN。
// 相邻点 τ 相同或 σ 为零会退化：σ = 0 的点（全零序列）斜率置 NaN，
// 后续噪声识别会把这些点标为"全零"而不是硬贴一种斜率。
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

// Len 返回曲线点数。
func (c *Curve) Len() int {
	if c == nil {
		return 0
	}
	return len(c.Points)
}

// MaxTau 返回曲线最大平均时间。
func (c *Curve) MaxTau() float64 {
	if c == nil || len(c.Points) == 0 {
		return 0
	}
	return c.Points[len(c.Points)-1].Tau
}

// Tau0Label 返回 τ0 的显示文本。
func (c *Curve) Tau0Label() string {
	return fmt.Sprintf("%g s", c.Tau0)
}
