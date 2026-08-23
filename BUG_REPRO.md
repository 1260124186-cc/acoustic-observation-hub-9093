# 修复前故障复现（Docker）

## 项目与标准命令
当前平台为 Docker Desktop Linux arm64。镜像构建命令：`docker build -f benzhi.Dockerfile -t go-acoustic-observation-hub__014-bug:20260823 .`。容器内标准命令：`go version`、`go build ./...`。

## 环境构建与编译
镜像构建成功，容器内 `go version` 与 `go build ./...` 均成功。

## 故障触发步骤
在容器内执行：

```text
go test -race -count=1 -run TestConcurrentAnalyzeHasSingleLifecycleOwner ./internal/httpapi
```

## 实际错误输出

```text
--- FAIL: TestConcurrentAnalyzeHasSingleLifecycleOwner (0.01s)
    regression_14_test.go:3: analyze results: ok=2 conflict=0
FAIL
FAIL	example.com/acoustic-observation-hub/internal/httpapi	0.779s
FAIL
```

## 期望行为
同一活动的并发分析请求应只有一个成功，另一个应返回冲突。
