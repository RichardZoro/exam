# 0110 任务 Agent 指南

## 范围

只在 `0110/` 目录内工作。本任务是“客服回复幻觉检测”。

## 必读文件

1. `../AGENTS.md`
2. `docs/task_description.md`
3. `docs/implementation_design.md`
4. `docs/design_audit.md`
5. `docs/execution_route.md`
6. `data/task4_replies.json`
7. `data/task4_ground_truth.json`

## 编码前门禁

- 先完善并确认 `docs/implementation_design.md`。
- 再执行 `docs/design_audit.md` 中的审计清单。
- 只有审计结论为“通过”后，才允许进入实际编码阶段。

## 实现要求

- 使用 Go。
- 构建独立 CLI，检测 `data/task4_replies.json` 中每条回复是否存在幻觉。
- 定义幻觉分类体系，并为每类幻觉定义严重程度。
- 将检测结果与 `data/task4_ground_truth.json` 进行对比。
- 计算漏检、误报，以及有用的 precision/recall 类指标。
- 支持确定性的离线执行。LLM 评审统一采用 mock/离线规则模拟，不接入真实 LLM API。
- 生成以下文件：
  - `reports/report.md`：面向业务方的幻觉检测报告。
  - `reports/report.json`：结构化检测结果和评估指标。
  - `README.md`：分类体系、检测方法、验证结果、误判分析、AI/工具使用情况和运行说明。

## 建议 CLI

```powershell
go run ./cmd/task0110 -input data/task4_replies.json -truth data/task4_ground_truth.json -out reports
```

## 验收清单

- 完成全部 20 条回复检测。
- 对每条被标记的回复列出幻觉类型、严重程度、证据和判断理由。
- 报告漏检、误报和误分类原因。
- 测试覆盖数据加载、规则/判断逻辑、指标计算和至少一个模糊 case。
- `gofmt` 和 `go test ./...` 通过。
