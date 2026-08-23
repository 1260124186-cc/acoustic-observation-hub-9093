# 修复前故障复现（Docker）

## 项目与标准命令
当前平台为 Docker Desktop Linux arm64。镜像构建命令：`docker build -f benzhi.Dockerfile -t go-acoustic-observation-hub__017-bug:20260823 .`。定向复现命令：`go test -count=1 -run TestSameFilenameFromDifferentSitesIsIndependentEvidence ./internal/httpapi`。

## 环境构建与编译
镜像构建完成后，容器内执行 `go version`、`go build ./...` 和 `go test ./...` 均成功；故障只在不同采样点提交同名录音的接收流程中出现。

## 故障触发步骤
创建观测后，依次上传两段名称相同、采样点不同的录音，第二段应作为独立现场证据被接收。

## 实际错误输出
```
site=willow-edge status=409 body={"error":"a recording with this name is already attached"}
```

## 期望行为
不同采样点的同名录音应分别保存并参与后续分析，累计录音数和时长应包含两段证据。
