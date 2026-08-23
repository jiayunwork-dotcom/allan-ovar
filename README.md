# allan-ovar

allan-ovar 是一个重叠 Allan 方差（overlapping Allan variance）核算命令行工具。用户给出钟差或频率偏差的等间隔采样（JSON），工具按 τ decade 计算 σ_y(τ)，并在 log τ–log σ 平面上识别白相位（斜率约 −1）、白频率（−1/2）与随机游走（+1/2）噪声占优的区段。它是时频稳定度分析的内核，不做闹钟或世界钟这类应用。

## 用法

```text
allan-ovar curve example/white-freq.json
```

`curve` 打印各 τ 的 σ_y 与逐点噪声标签，并输出合并后的区段识别。其它子命令：

```text
allan-ovar identify <算例.json>             只打印噪声区段识别
allan-ovar synth --out <文件.json> [参数]    合成白频率噪声并写算例
allan-ovar check <算例.json>                交叉规则自查（振幅加倍 / τ0 减半）
allan-ovar version / help
```

### 算例格式

`example/white-freq.json` 是预置的白频率噪声算例（N=2^11，τ0=1 s，振幅 1e-11），可直接运行：

```json
{
  "name": "white-freq",
  "kind": "fractional-frequency",
  "tau0_seconds": 1,
  "data": [ -2.399e-12, 9.122e-12, ... ]
}
```

- `kind`：`phase`（钟差，秒）或 `fractional-frequency`（频率偏差，默认）。相位数据在核算前转成 y_k = (x_{k+1} − x_k)/τ0。
- `tau0_seconds`：采样间隔，必须为正。
- `data`：等间隔采样值。

### 合成与交叉规则自查

```text
allan-ovar synth --out my-wf.json --n 4096 --tau0 1.0 --sigma 1e-11 --seed 7
allan-ovar check example/white-freq.json
```

`check` 验证两条交叉规则：白频率振幅加倍时整条 σ_y 曲线约上移 2 倍且斜率不变；采样间隔 τ0 减半（同一物理过程零阶保持重采样）时相同物理 τ 上的 σ_y 对得上。

## 关键约定

- 重叠 Allan 用相邻频率块平均之差估计，绝不用普通（非重叠）公式或样本标准差冒充。
- 平均时间 τ = m·τ0 不能超过记录长度的 1/3，也不能取满整段。
- 白频率噪声段斜率约 τ^(−1/2)。
- 全零序列 σ_y = 0；记录太短无法识别时如实报告"未知"，不硬贴噪声类型。

## 失败行为

点数太少（< 4）、τ0 ≤ 0、m < 1、τ > T/3、文件不存在或 JSON 非法，一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . curve example/white-freq.json
```

## 目录

- `internal/ovarl/` — 重叠 Allan 方差核心：校验、τ 网格、估算与对照
- `internal/noiseid/` — 局部斜率拟合、钉死区间分类与噪声区段识别
- `internal/frac/` — 频率/相位数据模型、JSON 读写、合成、重采样与交叉规则验证
- `example/` — 离线小算例
