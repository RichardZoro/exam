# 0111 任务 Agent 指南

## 范围

只在 `0111/` 目录内工作。本任务是“客服工单趋势分析”。

## 必读文件

1. `../AGENTS.md`
2. `docs/task_description.md`
3. `docs/implementation_design.md`
4. `docs/design_audit.md`
5. `docs/execution_route.md`
6. `docs/task5_ticket_fields.md`
7. `data/task5_tickets.json`

## 编码前门禁

- 先完善并确认 `docs/implementation_design.md`。
- 再执行 `docs/design_audit.md` 中的审计清单。
- 只有审计结论为“通过”后，才允许进入实际编码阶段。

## 实现要求

- 使用 Go。
- 构建独立 CLI，分析 `data/task5_tickets.json` 中的全部工单。
- 定义分析维度，例如时间趋势、分类分布、优先级、处理时长、满意度、未解决工单、重复主题和异常信号。
- 说明每个分析维度如何帮助客服主管做决策。
- 生成以下文件：
  - `reports/report.md`：面向业务方的趋势和异常报告。
  - `reports/report.json`：结构化统计、异常信号和适合图表展示的数据。
  - `README.md`：分析维度、关键发现、AI/工具使用情况和运行说明。

## 建议 CLI

```powershell
go run ./cmd/task0111 -input data/task5_tickets.json -out reports
```

## 验收清单

- 完成全部 50 条工单分析。
- 报告关键趋势、异常信号、支撑证据和建议跟进动作。
- 输出适合可视化展示的数据，即使最终展示形式是 Markdown 报告。
- 测试覆盖解析、分组、趋势计算、异常检测和未解决工单处理。
- `gofmt` 和 `go test ./...` 通过。
