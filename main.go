// Command allan-ovar 是重叠 Allan 方差（overlapping Allan variance）核算
// 命令行工具。
//
// 用户以 JSON 给出钟差或频率偏差的等间隔采样，工具按 τ decade 计算
// σ_y(τ)，并在 log τ–log σ 平面上识别白相位（斜率 −1）、白频率（−1/2）
// 与随机游走（+1/2）占优区段。
//
// 子命令：
//
//	allan-ovar curve <算例.json>         打印各 τ 的 σ_y 与噪声标签
//	allan-ovar identify <算例.json>     只打印噪声区段识别
//	allan-ovar synth --out <文件> ...   合成白频率噪声并写 example 算例
//	allan-ovar check <算例.json>        交叉规则自查（振幅加倍 / τ0 减半）
//	allan-ovar version                  打印版本
//	allan-ovar help                     显示帮助
//
// 所有错误写入 stderr 并以非零退出码结束；非法输入绝不静默给出数值。
package main

import (
	"fmt"
	"os"

	"allan-ovar/internal/frac"
	"allan-ovar/internal/noiseid"
	"allan-ovar/internal/ovarl"
)

// version 是 CLI 版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `allan-ovar —— 重叠 Allan 方差核算（时频稳定度）

用法:
  allan-ovar curve <算例.json>                打印各 τ 的 σ_y 与噪声标签
  allan-ovar identify <算例.json>             只打印噪声区段识别
  allan-ovar synth --out <文件.json> [参数]    合成白频率噪声并写算例
  allan-ovar check <算例.json>                交叉规则自查（振幅加倍 / τ0 减半）
  allan-ovar version                          打印版本
  allan-ovar help                             显示本帮助

算例示例:
  allan-ovar curve example/white-freq.json

synth 参数:
  --n 512           采样点数（默认 512）
  --tau0 1.0        采样间隔秒（默认 1.0）
  --sigma 1e-11     白频率振幅（默认 1e-11）
  --kind white-freq 合成种类（white-freq|white-phase|random-walk|mixture）
  --seed 7          随机种子（默认 7）
  --out <路径>      输出文件（必填）

说明:
  输入 JSON 字段：name（可选）、kind（"phase" 或 "fractional-frequency"，
  默认频率偏差）、tau0_seconds（采样间隔，秒）、data（等间隔采样数组）。
  点数太少、τ0≤0、m<1、τ 超过记录长度 1/3 一律报错并以非零退出码结束。
  记录太短无法识别噪声类型时如实报告"未知"，不硬贴一种类型。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 allan-ovar help 查看用法")
	}
	switch args[0] {
	case "curve":
		if len(args) < 2 {
			fail("curve 需要一个算例文件参数")
		}
		runCurve(args[1])
	case "identify":
		if len(args) < 2 {
			fail("identify 需要一个算例文件参数")
		}
		runIdentify(args[1])
	case "synth":
		runSynth(args[1:])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数")
		}
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("allan-ovar %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 allan-ovar help 查看用法", args[0])
	}
}

// runCurve 加载算例、计算重叠 Allan 曲线并打印曲线与噪声区段。
func runCurve(path string) {
	s, err := frac.LoadFile(path)
	if err != nil {
		fail("%v", err)
	}
	freq, err := s.Frequencies()
	if err != nil {
		fail("%v", err)
	}
	curve, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		fail("%v", err)
	}
	id, err := noiseid.Identify(curve)
	if err != nil {
		fail("%v", err)
	}
	rep := noiseid.NewCurveReport(curve, id)
	fmt.Print(rep.String())
	if tip := noiseid.SampleSizeAdvice(curve); tip != "" {
		fmt.Println(tip)
	}
}

// runIdentify 只打印噪声区段识别。
func runIdentify(path string) {
	s, err := frac.LoadFile(path)
	if err != nil {
		fail("%v", err)
	}
	freq, err := s.Frequencies()
	if err != nil {
		fail("%v", err)
	}
	curve, err := ovarl.BuildCurve(freq, s.Tau0)
	if err != nil {
		fail("%v", err)
	}
	id, err := noiseid.Identify(curve)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("数据: %s\n", s.Describe())
	if id.TooShort {
		fmt.Printf("识别: 未知（%s）\n", noiseid.TooShortExplanation(curve))
		return
	}
	fmt.Printf("区段: %s\n", id.Header())
	fmt.Print(id.Summary())
}

// runSynth 解析 --key value 参数并合成白频率噪声写为 JSON 算例。
func runSynth(args []string) {
	opt := frac.SynthOptions{
		Kind:  frac.SynthWhiteFreq,
		N:     512,
		Tau0:  1.0,
		Sigma: 1e-11,
		Seed:  7,
	}
	out := ""
	kindStr := "white-freq"
	for i := 0; i < len(args); i++ {
		key := args[i]
		if i+1 >= len(args) {
			fail("synth 参数 %s 缺少取值", key)
		}
		val := args[i+1]
		i++
		switch key {
		case "--n":
			if _, err := fmt.Sscanf(val, "%d", &opt.N); err != nil {
				fail("--n 需要整数，实际 %q", val)
			}
		case "--tau0":
			if _, err := fmt.Sscanf(val, "%g", &opt.Tau0); err != nil {
				fail("--tau0 需要数值，实际 %q", val)
			}
		case "--sigma":
			if _, err := fmt.Sscanf(val, "%g", &opt.Sigma); err != nil {
				fail("--sigma 需要数值，实际 %q", val)
			}
		case "--seed":
			if _, err := fmt.Sscanf(val, "%d", &opt.Seed); err != nil {
				fail("--seed 需要整数，实际 %q", val)
			}
		case "--kind":
			kindStr = val
		case "--out":
			out = val
		default:
			fail("synth 未知参数 %q", key)
		}
	}
	if out == "" {
		fail("synth 缺少 --out <路径>")
	}
	switch kindStr {
	case "white-freq", "white-phase", "random-walk":
		opt.Kind = frac.SynthKind(kindStr)
	case "mixture":
		opt.Kind = frac.SynthMixture
		if opt.SigmaPhase == 0 && opt.SigmaFreq == 0 {
			opt.SigmaPhase = opt.Sigma
			opt.SigmaFreq = opt.Sigma
			opt.RWSigma = opt.Sigma * 1e-4
		}
	default:
		fail("未知合成种类 %q", kindStr)
	}
	series, err := frac.Synthesize(opt)
	if err != nil {
		fail("%v", err)
	}
	if err := frac.WriteFile(out, series); err != nil {
		fail("%v", err)
	}
	fmt.Printf("已合成 %s 并写入 %s（N=%d，seed=%d）\n",
		series.Name, out, series.Length(), opt.Seed)
}

// runCheck 对算例执行交叉规则自查：振幅加倍与 τ0 减半重采样。
func runCheck(path string) {
	s, err := frac.LoadFile(path)
	if err != nil {
		fail("%v", err)
	}
	amp, err := frac.CheckAmplitudeDoubling(s)
	if err != nil {
		fail("%v", err)
	}
	res, err := frac.CheckResampleTau0(s)
	if err != nil {
		fail("%v", err)
	}
	fmt.Printf("== 交叉规则自查：%s ==\n", s.Describe())
	fmt.Printf("规则1 振幅加倍 ⇒ σ_y 上移约 2 倍、斜率不变\n")
	fmt.Printf("  共同 τ 点 σ_y 比值（×2 后/原）几何平均 = %.4g\n", amp.MeanRatio)
	fmt.Printf("  相对 2 的最大偏离 = %.2f %%\n", amp.MaxRelativeDevPercent)
	fmt.Printf("  斜率类型集合不变  = %v\n", amp.SlopeTypesPreserved)
	fmt.Printf("  结果              = %s\n", passWord(amp.Pass))
	fmt.Printf("规则2 τ0 减半（重采样）⇒ 同一物理 τ 上 σ_y 对得上\n")
	fmt.Printf("  共同物理 τ 点数     = %d\n", res.CommonTaus)
	fmt.Printf("  σ_y 比值几何平均    = %.4g\n", res.MeanRatio)
	fmt.Printf("  最大相对偏差        = %.2f %%\n", res.MaxRelativeDevPercent)
	fmt.Printf("  结果                = %s\n", passWord(res.Pass))
}

// passWord 把布尔结果转成 PASS/FAIL 文本。
func passWord(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "allan-ovar: "+format+"\n", a...)
	os.Exit(1)
}
