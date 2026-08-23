# 野外声景观测协调服务

这是一个面向生物多样性研究团队的本地 HTTP 服务。野外采样员创建观测活动并登记录音片段，研究协调员触发分析，生态研究员读取报告和稀有物种线索通知。

## 目录

- `cmd/observatory`：服务启动入口。
- `internal/domain`：观测、片段、分析与报告的状态规则和输入校验。
- `internal/store`：内存仓储与并发保护。
- `internal/ingest`：观测和录音片段登记、清单构建。
- `internal/analysis`：并发分析队列、信号评分和归集。
- `internal/report`：报告构建和 API 视图渲染。
- `internal/alert`：稀有线索通知记录。
- `internal/httpapi`：健康检查、观测、片段、分析和报告 HTTP 接口。

## 启动、构建与测试

```bash
go build ./...
go test ./...
PORT=8080 go run ./cmd/observatory
```

可通过 `PORT` 修改监听端口，默认值是 `8080`。项目仅使用 Go 标准库，无需额外运行时环境。

## API 入口

- `GET /healthz`：服务健康状态。
- `POST /v1/observations`：创建观测活动，输入区域、日期和生态标签。
- `POST /v1/observations/{id}/recordings`：登记采样点、文件名和片段时长。
- `POST /v1/observations/{id}/analyze`：完成一次信号分析并构建报告。
- `GET /v1/observations/{id}/report`：读取分析报告和物种线索。

演示入口会在内存中构造完整的野外采样流程，方便验证服务的创建、采集、分析和报告能力。
