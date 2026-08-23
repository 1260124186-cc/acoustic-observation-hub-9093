# 修复前故障复现（Docker）

## 项目与标准命令
当前平台为 Docker Desktop Linux arm64。镜像构建命令：`docker build -f benzhi.Dockerfile -t go-acoustic-observation-hub__018-bug:20260823 .`。定向复现命令：`go test -count=1 -run TestRareAlertIsScopedToItsObservation ./internal/httpapi`。

## 环境构建与编译
镜像构建完成后，容器内执行 `go version`、`go build ./...` 和 `go test ./...` 均成功；故障只在两条独立观测先后识别出同类稀有声纹并读取报告时出现。

## 故障触发步骤
先完成第一条包含稀有声纹的观测，再完成第二条包含同类稀有声纹的观测，然后读取第二条观测的报告。

## 实际错误输出
```
missing scoped rare alert: ... "alerts":null ...
```

## 期望行为
每条观测应保留自己的稀有提醒；先前活动的提醒不能抑制或隐藏后续活动的同类提醒。
