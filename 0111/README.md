# 0111 客服工单趋势分析

本目录实现了一个离线 Go CLI，用于分析 `data/task5_tickets.json` 中的 50 条客服工单，并生成业务侧可读的 Markdown 报告和结构化 JSON 报告。

## 运行方式

在 `0111` 目录内执行：

```powershell
go run ./cmd/task0111 -input data/task5_tickets.json -out reports
```

如果当前工作目录是仓库根目录，则执行：

```powershell
go run ./0111/cmd/task0111 -input 0111/data/task5_tickets.json -out 0111/reports
```

输出文件：

- `reports/report.md`：面向客服主管的趋势、异常和管理建议。
- `reports/report.json`：结构化统计、异常信号和适合图表展示的数据。
- `reports/0111-run.png`：人工保留的运行结果截图；实际数据输出以 `report.md` 和 `report.json` 为准。

## 交付物对应关系

| 题目要求 | 本目录对应内容 |
| --- | --- |
| README：分析维度设计、关键发现、AI 工具使用情况 | 当前 `README.md` |
| 开发工具截图 | 统一使用 `../task_process_report/screenshots/root-ide.png`，展示 IDE、Codex/Agent 和终端环境 |
| 运行结果截图 | `reports/0111-run.png`；本任务实际输出为 `reports/report.md` 和 `reports/report.json` |
| 线上地址或 GitHub 链接 | <https://github.com/RichardZoro/exam/tree/main/0111> |

## 分析维度

- 时间趋势：按日统计工单量、高优先级、未解决数、平均时长和满意度，用于判断哪几天出现集中波动。
- 分类分布：统计各问题类型占比、平均处理时长、低满意度和未解决数，用于确定专项治理优先级。
- 优先级分布：检查高优先级工单是否过度集中，以及是否伴随低满意度和未解决风险。
- 渠道分布：比较在线和电话渠道的时长、满意度和未解决情况，用于调整接待和升级资源。
- 处理时长：计算平均值、中位数和长耗时阈值，定位 SLA 风险工单。
- 满意度：识别评分 <= 2 的低满意度工单和低满意度分类。
- 未解决工单：输出未闭环工单清单，支持主管逐单跟进。
- 重复主题：基于关键词归纳退款延迟、物流停滞、重复扣款等反复出现的问题。

## 关键发现

- 样本总量为 50 单，时间范围为 2024-06-01 09:15 至 2024-06-11 15:45。
- 未解决工单 8 单，未解决率 16.0%，主要集中在退款退货类。
- 平均处理时长 19.69 小时，中位数 7 小时，长耗时阈值为 47.26 小时；长耗时工单主要来自退款退货。
- 平均满意度 2.36，低满意度工单 27 单；投诉、退款退货、物流查询是满意度风险最高的分类。
- 支付问题 16 单，占比 32.0%；退款退货 13 单，占比 26.0%；两类问题合计超过半数。
- 重复主题中，退款延迟命中 13 单，物流停滞命中 8 单，重复扣款命中 4 单。

## 异常发现

CLI 当前输出 17 条异常信号，重点包括：

- 退款退货未解决聚集：未解决 5 单，占该类 38.5%。
- 高优先级未解决聚集：高优先级工单 31 单，其中 7 单未解决。
- 超长处理工单：8 单达到长耗时条件，代表工单包括 T031、T007、T047、T042。
- 低满意度分类：投诉平均满意度 1.00，退款退货 2.00，物流查询 2.13。
- 重复主题：退款延迟、物流停滞、重复扣款均反复出现，适合沉淀知识库和专项排查。

## 实现说明

项目结构：

```text
0111/
  cmd/task0111/main.go
  internal/data/
  internal/stats/
  internal/anomaly/
  internal/report/
  reports/report.md
  reports/report.json
```

实现只使用 Go 标准库，默认离线可运行，不依赖 LLM API、外部服务或网络。

## AI 和工具使用情况

本任务从需求拆解、设计审计、Go CLI 实现、测试修复到报告生成，均由 Codex 执行完成。

程序运行时不调用真实 LLM API，不需要 API Key，也不访问模型服务。该任务本身为结构化工单数据分析，分析逻辑全部由 Go 标准库和本地确定性规则完成，结果可离线复现。

## 验证命令

```powershell
gofmt -w cmd/task0111/main.go internal/data/ticket.go internal/stats/analysis.go internal/anomaly/anomaly.go internal/report/report.go internal/data/ticket_test.go internal/stats/analysis_test.go internal/anomaly/anomaly_test.go internal/report/report_test.go
go test ./...
```

以上验证命令默认在 `0111` 目录内执行；从仓库根目录执行测试时可使用 `go test ./0111/...`。
