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

先创建带 wetland 标签的 north marsh 活动，依次上传 reed-bed、willow-edge、open-water 的三段录音（180、240、210 秒），调用分析入口。

通过服务的 `POST /v1/observations`、`POST /v1/observations/{id}/recordings`、`POST /v1/observations/{id}/analyze` 和需要时的 `GET /v1/observations/{id}/report` 依次触发。

## 实际错误输出

```text
POST /v1/observations/{id}/analyze
{"report":{"observation_id":"obs-1787450921827366000","summary":"north marsh observation on 2026-08-23 combined 3 recordings across 630 seconds from open-water, reed-bed, willow-edge. Detected signals: marsh-warbler 0.92; nightjar 0.91. Follow-up advised (policy-review). Evidence quality: usable evidence score=96; 3 recordings, 2 signals, 3 sites; checksum linkage is complete; dominant site is reed-bed; duration distribution is within field-study guidance; duration spread merits review; high-confidence evidence is present; highest priority label is marsh-warbler; provenance fingerprint 794248fc818b80bbc5d4; rare signal threshold was reached; recording and analysis evidence are linked; recordings cover multiple capture sites; recordings were registered in the same second; sampling cadence is coincident; signal mix spans several acoustic labels; site coverage is broad Follow-up advised (broad, field-evidence-v1).","signals":[{"label":"marsh-warbler","confidence":0.92,"recordings":1,"rare":true},{"label":"nightjar","confidence":0.91,"recordings":2,"rare":true}],"generated_at":"2026-08-23T02:08:41.88027Z"},"state":"reported"}

HTTP_STATUS:200
```

## 期望行为

多采样点且时长充足的可用证据不应附加 Follow-up advised 提示。
