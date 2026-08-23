# 修复前故障复现（Docker）

## 项目与标准命令

项目为 Go HTTP 服务，启动命令：

```bash
PORT=18054 go run ./cmd/observatory
```

镜像构建命令：

```bash
docker build -f benzhi.Dockerfile .
```

## 环境构建与编译

在实际验证平台 `linux/arm64` 上，Docker 镜像构建成功，容器内执行 `go version` 得到 `go version go1.24.0 linux/arm64`，并且 `go build ./...` 通过。

## 故障触发步骤

创建带 `wetland` 标签的 `north marsh` 观测，上传 `evening-call.wav`（`reed-bed`、120 秒）并调用分析入口。分析返回 `reported` 后，调用关闭入口：

```text
POST /v1/observations/{id}/close
```

## 实际错误输出

```text
HTTP_STATUS:409
{"error":"observation is not ready to close"}
```

## 期望行为

已经生成报告的观测应由关闭入口确认进入 `closed`，后续报告读取也应显示同一终态。
