# 修复前故障复现（Docker）

## 项目与标准命令
当前平台为 Docker Desktop Linux arm64。镜像构建命令：`docker build -f benzhi.Dockerfile -t go-acoustic-observation-hub__015-bug:20260823 .`。容器内标准命令：`go version`、`go build ./...`。

## 环境构建与编译
镜像构建成功，容器内 `go version` 与 `go build ./...` 均成功。

## 故障触发步骤
在容器内执行：

```text
go test -count=1 -run TestFailedAnalysisLeavesObservationRetryable ./internal/app
```

## 实际错误输出

```text
--- FAIL: TestFailedAnalysisLeavesObservationRetryable (5.00s)
    regression_15_test.go:3: state=analyzing, want collecting after failed analysis
FAIL
FAIL	example.com/acoustic-observation-hub/internal/app	5.821s
FAIL
```

## 期望行为
分析通道中断后，观测应恢复为 collecting，允许后续重试。
