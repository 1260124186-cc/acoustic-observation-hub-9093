# acoustic-observation-hub__015 Docker 交付说明

## 项目概览
- 这是一个面向生物多样性研究团队的本地 HTTP 服务。野外采样员创建观测活动并登记录音片段，研究协调员触发分析，生态研究员读取报告和稀有物种线索通知。
- Go module: `example.com/acoustic-observation-hub`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/observatory
```

## Docker 构建

```bash
./build_benzhi_docker.sh acoustic-observation-hub__015-benzhi linux/amd64
docker run --rm -it acoustic-observation-hub__015-benzhi bash
```

## 环境

- 基础镜像: `golang:1.24.0`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `16`, `20`, `8080`
