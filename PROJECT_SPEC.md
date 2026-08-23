# 野外声景观测协调服务

## 项目目标
为生物多样性研究团队协调野外录音片段的采集、分析和报告产出。服务将一次观测活动中的音频片段编排为可追踪的分析批次，并在发现罕见物种线索时保留通知记录。

## 用户角色
- 野外采样员：创建观测活动并上传录音片段元数据。
- 研究协调员：触发批次分析并查看分析进度。
- 生态研究员：读取完成报告和稀有线索通知。

## 核心实体
- Observation：一次具有区域、时间窗和状态的野外观测活动。
- Recording：归属某个观测活动的音频片段及其时长、来源和校验摘要。
- AnalysisRun：对录音片段进行分类和聚合的异步分析运行。
- SpeciesSignal：从分析结果中提取的物种线索和置信度。
- FieldReport：面向研究人员的观测汇总报告。
- AlertNotice：稀有线索达到阈值后生成的通知记录。

## 业务流程
### 创建观测活动
采样员通过 `POST /v1/observations` 提交区域、采样日期和标签。服务校验活动信息，生成待采集的 Observation，并返回唯一标识。

### 接收录音片段
采样员通过 `POST /v1/observations/{id}/recordings` 提交片段名称、时长和采集点。服务校验活动处于可采集状态，登记 Recording，更新活动统计信息。

### 触发分析并产出报告
研究协调员通过 `POST /v1/observations/{id}/analyze` 请求分析。服务将 Recording 放入分析队列，等待全部结果归集，生成 SpeciesSignal、FieldReport，并为超过稀有阈值的信号保存 AlertNotice。

### 查询结果
生态研究员通过 `GET /v1/observations/{id}/report` 获取分析状态、物种线索和可读报告文本。

## 状态与规则
Observation 依次经历 `draft`、`collecting`、`analyzing`、`reported` 和 `closed`。只有 collecting 状态允许录入片段；至少一条录音才能分析；只有 reported 状态允许关闭。每个录音时长必须为正，分析运行只可完成一次，通知只为置信度不低于 0.82 的稀有信号生成。

## 接口与验证
- `GET /healthz` 返回服务状态。
- `POST /v1/observations` 创建观测活动。
- `POST /v1/observations/{id}/recordings` 接收录音片段。
- `POST /v1/observations/{id}/analyze` 完成一次分析和报告构建。
- `GET /v1/observations/{id}/report` 查询报告。
- `POST /v1/demo/ingest`、`POST /v1/demo/analyze`、`POST /v1/demo/report` 是相互独立的真实演示入口，用于验证三个完整工作流。
