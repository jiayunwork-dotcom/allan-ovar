# allan-ovar：重叠 Allan 方差核算与噪声类型识别命令行工具

allan-ovar 读入钟差或频率偏差的等间隔采样 JSON，按 τ decade 计算重叠 Allan 标准差 σ_y(τ)，并在 log τ–log σ 平面上识别白相位（−1）、白频率（−1/2）、随机游走（+1/2）噪声区段。

## 构建 / 运行 / 测试

```text
go build ./...
go run . curve example/white-freq.json
go test ./...
```

其他子命令见项目 `README.md`：`identify`、`synth`、`check`、`version`、`help`。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
