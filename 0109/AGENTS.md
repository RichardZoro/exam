# 0109 任务 Agent 指南

## 范围

只在 `0109/` 目录内工作。本任务是“自动回复质量评估流水线”。

## 必读文件

1. `../AGENTS.md`
2. `docs/task_description.md`
3. `docs/implementation_design.md`
4. `docs/design_audit.md`
5. `docs/execution_route.md`
6. `docs/task3_eval_criteria.md`
7. `data/task3_auto_replies.json`
8. `data/task3_human_ref.json`

## 编码前门禁

- 先完善并确认 `docs/implementation_design.md`。
- 再执行 `docs/design_audit.md` 中的审计清单。
- 只有审计结论为“通过”后，才允许进入实际编码阶段。

## 实现要求

- 使用 Go。
- 构建独立 CLI，对 `data/task3_auto_replies.json` 中的每条回复进行评分。
- 基于 `docs/task3_eval_criteria.md` 定义至少 3 个可自动评估的质量指标。
- 使用 `data/task3_human_ref.json` 验证或校准评估方法。
- 支持确定性的离线执行。LLM 评审统一采用 mock/离线规则模拟，不接入真实 LLM API。
- 生成以下文件：
  - `reports/report.md`：面向业务方的评估报告。
  - `reports/report.json`：结构化评分结果和最差 case。
  - `README.md`：指标定义、评估方法、局限性、AI/工具使用情况和运行说明。

## 建议 CLI

```powershell
go run ./cmd/task0109 -input data/task3_auto_replies.json -refs data/task3_human_ref.json -out reports
```

## 验收清单

- 完成全部 20 条回复评分。
- 报告整体得分、各指标分布、最差 3 条 case 及分析。
- 测试覆盖数据加载、指标评分、聚合统计和最差 case 选择。
- `gofmt` 和 `go test ./...` 通过。
