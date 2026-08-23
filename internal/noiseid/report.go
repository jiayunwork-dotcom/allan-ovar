package noiseid

import (
	"fmt"
	"strings"

	"allan-ovar/internal/ovarl"
)

// CurveReport 是曲线+识别的文本报告。buildString 按固定宽度列排版，
// 供 CLI 子命令 curve/identify 直接输出。
type CurveReport struct {
	Curve    *ovarl.Curve
	Identify *Identification
}

// NewCurveReport 构造报告；identification 为 nil 时只打印数值曲线。
func NewCurveReport(c *ovarl.Curve, id *Identification) *CurveReport {
	return &CurveReport{Curve: c, Identify: id}
}

// String 生成报告全文。
func (r *CurveReport) String() string {
	if r == nil || r.Curve == nil {
		return ""
	}
	var b strings.Builder
	c := r.Curve
	total := float64(c.N) * c.Tau0
	fmt.Fprintf(&b, "== 重叠 Allan 方差曲线 ==\n")
	fmt.Fprintf(&b, "采样点数 N      = %d\n", c.N)
	fmt.Fprintf(&b, "采样间隔 τ0     = %s\n", ovarl.FormatTau(c.Tau0))
	fmt.Fprintf(&b, "记录长度 T      = %s\n", ovarl.FormatTau(total))
	fmt.Fprintf(&b, "允许最大平均时间 = T/3 = %s\n", ovarl.FormatTau(total/3))
	fmt.Fprintf(&b, "\n")
	fmt.Fprintf(&b, "%-10s %-14s %-10s %s\n", "τ (s)", "σ_y(τ)", "局部斜率", "噪声类型")
	for i, p := range c.Points {
		t := ""
		if r.Identify != nil && i < len(r.Identify.Points) {
			t = r.Identify.Points[i].Type.Describe()
		}
		fmt.Fprintf(&b, "%-10s %-14s %-10s %s\n",
			ovarl.FormatTau(p.Tau), ovarl.FormatSigma(p.Sigma),
			ovarl.FormatSlope(p.Slope), t)
	}
	if r.Identify == nil {
		return b.String()
	}
	b.WriteString("\n")
	b.WriteString(r.Identify.Summary())
	return b.String()
}

// Summary 生成识别区段摘要文本。
func (id *Identification) Summary() string {
	var b strings.Builder
	if id == nil {
		return ""
	}
	if id.TooShort {
		b.WriteString("== 噪声类型识别 ==\n")
		b.WriteString("记录太短：有效斜率点不足，无法识别噪声类型 → 未知\n")
		return b.String()
	}
	b.WriteString("== 噪声类型识别（区段） ==\n")
	if len(id.Regions) == 0 {
		b.WriteString("（无区段）\n")
		return b.String()
	}
	b.WriteString(fmt.Sprintf("%-24s %-10s %-8s %s\n",
		"τ 范围 (s)", "斜率约", "点数", "噪声类型"))
	for _, r := range id.Regions {
		b.WriteString(fmt.Sprintf("[%s, %s]   %-10s %-8d %s\n",
			ovarl.FormatTau(r.StartTau), ovarl.FormatTau(r.EndTau),
			ovarl.FormatSlope(r.MeanSlope), r.Points, r.Type.Describe()))
	}
	dom := id.Dominant()
	if dom != Unknown {
		b.WriteString(fmt.Sprintf("占优类型：%s\n", dom.Describe()))
	} else {
		b.WriteString("占优类型：未知（各区段斜率未落入钉死区间）\n")
	}
	return b.String()
}

// Header 返回识别报告的表头，供 need help 时展示。
func (id *Identification) Header() string {
	if id == nil {
		return ""
	}
	types := id.TypesPresent()
	parts := make([]string, 0, len(types))
	for _, t := range types {
		parts = append(parts, fmt.Sprintf("%s(%s)", t.ChineseName(), t.IdealSlope()))
	}
	return strings.Join(parts, " / ")
}
