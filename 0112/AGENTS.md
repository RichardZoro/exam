# 0112 任务 Agent 指南

## 范围

只在 `0112/` 目录内工作。本任务是“知识库条目质量治理”。

## 必读文件

1. `../AGENTS.md`
2. `docs/task_description.md`
3. `docs/implementation_design.md`
4. `docs/design_audit.md`
5. `docs/execution_route.md`
6. `docs/task6_business_context.md`
7. `data/task6_kb_articles.json`

## 编码前门禁

- 先完善并确认 `docs/implementation_design.md`。
- 再执行 `docs/design_audit.md` 中的审计清单。
- 只有审计结论为“通过”后，才允许进入实际编码阶段。

## 实现要求

- 使用 Go。
- 构建独立 CLI，扫描 `data/task6_kb_articles.json` 中的全部知识库条目。
- 定义问题类型，例如内容过时、规则冲突、重复或重叠条目、覆盖缺失、回答模糊、步骤不完整和高风险表述。
- 使用 `docs/task6_business_context.md` 作为判断内容过时或规则冲突的规则来源。
- 生成具体治理建议：修改、合并、删除或新增条目。
- 支持确定性的离线执行。LLM 评审统一采用 mock/离线规则模拟，不接入真实 LLM API。
- 生成以下文件：
  - `reports/report.md`：面向业务方的知识库治理报告。
  - `reports/report.json`：结构化问题列表、问题分布和优先处理动作。
  - `README.md`：问题分类体系、检测方法、治理建议逻辑、AI/工具使用情况和运行说明。

## 建议 CLI

```powershell
go run ./cmd/task0112 -input data/task6_kb_articles.json -context docs/task6_business_context.md -out reports
```

## 验收清单

- 完成全部 40 条知识库条目扫描。
- 报告问题数量、问题分布、优先处理顺序和具体整改动作。
- 每个被标记的问题都包含证据。
- 测试覆盖解析、业务规则检查、重复/冲突检测和优先级排序。
- `gofmt` 和 `go test ./...` 通过。
