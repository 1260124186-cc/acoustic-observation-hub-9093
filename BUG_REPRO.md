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

先创建带 wetland 标签的 north marsh 活动，上传 dawn-call.wav（reed-bed，120 秒），调用分析入口。

通过服务的 `POST /v1/observations`、`POST /v1/observations/{id}/recordings`、`POST /v1/observations/{id}/analyze` 和需要时的 `GET /v1/observations/{id}/report` 依次触发。

## 实际错误输出

```text
POST /v1/observations/{id}/analyze
{"error":"cannot close observation in analyzing state"}

HTTP_STATUS:409
```

## 期望行为

分析完成后应返回 HTTP 200，且响应中的 state 应为 reported。
