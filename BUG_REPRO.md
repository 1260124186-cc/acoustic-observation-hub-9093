# 修复前故障复现（Docker）

## 项目与标准命令
当前平台为 Docker Desktop Linux arm64。镜像构建命令：`docker build -f benzhi.Dockerfile -t go-acoustic-observation-hub__016-bug:20260823 .`。定向复现命令：`go test -count=1 -run TestRareAlertDoesNotBlockClosingReportedObservation ./internal/httpapi`。

## 环境构建与编译
镜像构建完成后，容器内执行 `go version`、`go build ./...` 和 `go test ./...` 均成功；故障只在注入回归用例的已报告稀有提醒关闭流程中出现。

## 故障触发步骤
创建观测并上传包含稀有声纹的录音，触发分析使活动进入已报告状态，再通过关闭入口归档活动。

## 实际错误输出
```
close=409 {"error":"alerts must be acknowledged before closure"}
```

## 期望行为
提醒已经随报告记录时，关闭入口应返回成功并把活动归档，而不是把已发送提醒当成阻塞资源。
