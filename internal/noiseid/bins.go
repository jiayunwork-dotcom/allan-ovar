package noiseid

// 钉死斜率区间：落在区间内的局部斜率归为对应噪声类型，落在区间外的
// 过渡斜率归 Unknown。区间边界按惯例归到"斜率较缓"一侧，避免相邻类型
// 在同一边界值上重复归类。
//
//	白相位   s ∈ [−1.25, −0.75)
//	白频率   s ∈ [−0.75, −0.25)
//	随机游走 s ∈ [+0.25, +0.75]
//
// 区间之外的（例如 −0.2 或 −1.4 或 +0.1）都是过渡/异常斜率 → Unknown。
// 这些阈值是硬编码的判据，修改它们会同时改变区段识别行为，因此集中
// 放在本文件，测试可以逐边界验证。

// WhitePhaseSlopeMin 是白相位区间的下限。
const WhitePhaseSlopeMin = -1.25

// WhitePhaseSlopeMax 是白相位区间的上限（不含）。
const WhitePhaseSlopeMax = -0.75

// WhiteFreqSlopeMin 是白频率区间的下限（含）。
const WhiteFreqSlopeMin = -0.75

// WhiteFreqSlopeMax 是白频率区间的上限（不含）。
const WhiteFreqSlopeMax = -0.25

// RandomWalkSlopeMin 是随机游走区间的下限（含）。
const RandomWalkSlopeMin = 0.25

// RandomWalkSlopeMax 是随机游走区间的上限（含）。
const RandomWalkSlopeMax = 0.75

// MinSlopePoints 是有效识别所需的最少斜率点数。相邻 τ 点之间产生一个
// 斜率；少于两个斜率点（曲线 < 3 个 τ 点）时记录太短，只能报 Unknown。
const MinSlopePoints = 2
