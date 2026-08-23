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

先创建带 wetland 标签的 north marsh 活动，上传 rare-night-call.wav（reed-bed，90 秒），调用分析入口，再读取报告入口。

通过服务的 `POST /v1/observations`、`POST /v1/observations/{id}/recordings`、`POST /v1/observations/{id}/analyze` 和需要时的 `GET /v1/observations/{id}/report` 依次触发。

## 实际错误输出

```text
POST /v1/observations/{id}/analyze
{"report":{"observation_id":"obs-1787450924394143000","summary":"north marsh observation on 2026-08-23 combined 1 recordings across 90 seconds from reed-bed. Detected signals: nightjar 0.91. Evidence quality: review evidence score=50; 1 recordings, 1 signals, 1 sites; all recordings originate from one site; checksum linkage is complete; dominant site is reed-bed; duration distribution is within field-study guidance; high-confidence evidence is present; highest priority label is nightjar; only one capture time is available; provenance fingerprint 49aedfa6b57a33d4d179; rare signal threshold was reached; recording and analysis evidence are linked; sampling cadence is coincident; signal mix has moderate variation Follow-up advised (thin, field-evidence-v1).","signals":[{"label":"nightjar","confidence":0.91,"recordings":1,"rare":true}],"generated_at":"2026-08-23T02:08:44.441626Z"},"state":"reported"}

HTTP_STATUS:200
GET /v1/observations/{id}/report
{"observation":{"id":"obs-1787450924394143000","region":"north marsh","sample_date":"2026-08-23","tags":["wetland"],"state":"reported","created_at":"2026-08-23T02:08:44.394143Z","updated_at":"2026-08-23T02:08:44.441676Z","recording_count":1,"total_seconds":90},"report":{"observation_id":"obs-1787450924394143000","summary":"north marsh observation on 2026-08-23 combined 1 recordings across 90 seconds from reed-bed. Detected signals: nightjar 0.91. Evidence quality: review evidence score=50; 1 recordings, 1 signals, 1 sites; all recordings originate from one site; checksum linkage is complete; dominant site is reed-bed; duration distribution is within field-study guidance; high-confidence evidence is present; highest priority label is nightjar; only one capture time is available; provenance fingerprint 49aedfa6b57a33d4d179; rare signal threshold was reached; recording and analysis evidence are linked; sampling cadence is coincident; signal mix has moderate variation Follow-up advised (thin, field-evidence-v1).","signals":[{"label":"nightjar","confidence":0.91,"recordings":1,"rare":true}],"generated_at":"2026-08-23T02:08:44.441626Z"},"alerts":null,"species_summary":"north marsh observation on 2026-08-23 combined 1 recordings across 90 seconds from reed-bed. Detected signals: nightjar 0.91. Evidence quality: review evidence score=50; 1 recordings, 1 signals, 1 sites; all recordings originate from one site; checksum linkage is complete; dominant site is reed-bed; duration distribution is within field-study guidance; high-confidence evidence is present; highest priority label is nightjar; only one capture time is available; provenance fingerprint 49aedfa6b57a33d4d179; rare signal threshold was reached; recording and analysis evidence are linked; sampling cadence is coincident; signal mix has moderate variation Follow-up advised (thin, field-evidence-v1). | nightjar:rare"}

HTTP_STATUS:200
```

## 期望行为

完成稀有声纹分析后，读取同一活动的报告应保留该活动的一条提醒记录。
