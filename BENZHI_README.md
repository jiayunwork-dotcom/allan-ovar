Go 实现的重叠 Allan 方差时频稳定度分析服务，默认启动 HTTP 在 :8080 提供 Allan 曲线计算与噪声类型识别接口，也可通过 curve/identify/synth/check 子命令在命令行对 JSON 采样数据做离线分析。

## 构建与启动

```bash
go build -o allan-ovar .
./allan-ovar                                # 启动 HTTP 服务 :8080
./allan-ovar curve example/white-freq.json  # 命令行计算
```

## 评测镜像

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh allan-ovar
```
