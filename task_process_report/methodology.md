# Codex 执行方法论补充

本文档根据本次会话推进过程整理，用于说明本项目采用什么方式完成任务，以及后续 Agent 或人工审阅者应如何理解这些交付物。

## 1. 执行方式

本项目不是人工逐个编码完成，而是由 Codex 作为主要执行 Agent 完成全流程工作。执行范围包括：

- 阅读并整理各题目 `task_description.md`。
- 为根目录和子任务编写 Agent 执行规范。
- 为每个子任务编写执行路线、实现设计和设计审计文档。
- 在设计审计通过后实现 Go CLI、核心逻辑、测试和报告。
- 修正 README、运行命令、Go workspace、截图说明和恢复状态记录。

人工角色主要是提出约束、校正交付口径、补充截图和验收结果。

## 2. 任务拆分原则

四个题目按目录拆分为独立子任务：

| 目录 | 子任务 | 实现方向 |
| --- | --- | --- |
| `0109/` | 自动回复质量评估 | 用离线评分规则评估自动回复质量，输出指标、总分和最差 case |
| `0110/` | 客服回复幻觉检测 | 用离线规则识别与知识库或业务规则冲突的回复，并计算检出率 |
| `0111/` | 客服工单趋势分析 | 对工单数据做统计、异常识别和主管侧建议 |
| `0112/` | 知识库质量治理 | 根据业务规则扫描 FAQ 的过时、冲突、重复和缺失问题 |

每个子任务保持独立 Go module，根目录通过 `go.work` 统一管理，避免子任务之间互相耦合。

## 3. 设计先行和审计

本次执行遵循“先设计、再审计、后编码”的顺序：

1. 阅读任务说明和数据。
2. 编写 `docs/execution_route.md`，记录需求执行路线。
3. 编写 `docs/implementation_design.md`，记录模块划分、数据流和报告结构。
4. 编写 `docs/design_audit.md`，确认设计满足题目交付物、离线运行和可测试要求。
5. 审计通过后再实现代码。

这样做的目的，是让后续 Agent 或人工审阅者能追溯为什么采用当前实现方式，而不是只看到最终代码。

## 4. LLM 能力处理原则

题目中涉及 LLM API 或 AI 检测能力的部分，统一采用 mock/离线规则实现。

本项目运行时代码不调用真实 LLM API，不需要 API Key，也不访问模型服务。所有评估、检测、分析和治理逻辑都在 Go 代码中以确定性规则完成，保证离线可运行、结果可复现。

需要区分两件事：

- 任务完成过程依赖 Codex 执行。
- 程序运行时不依赖真实 LLM API。

## 5. 交付物组织

根目录交付物用于统一说明和恢复：

- `README.md`：GitHub 首页总览和运行入口。
- `AGENTS.md`、`CLAUDE.md`、`CODEX.md`：AI Agent 执行规范。
- `IMPLEMENTATION_PATH.md`：整体实现路径和方法。
- `task_status.md`、`task_status_history.md`：状态和恢复记录。
- `task_process_report/`：流程报告、截图说明和方法论补充。

子任务交付物用于独立验收：

- `README.md`：严格对应题目要求说明方法、结果、AI 工具使用情况和交付物。
- `docs/execution_route.md`：执行路线。
- `docs/implementation_design.md`：实现设计。
- `docs/design_audit.md`：设计审计。
- `cmd/`、`internal/`：Go CLI 和业务逻辑。
- `reports/report.md`：业务可读报告。
- `reports/report.json`：结构化结果。
- `reports/*-run.png`：人工运行截图。

## 6. 截图口径

截图不使用单独截图 skill 或截图 Agent，由人工完成。

- 根目录只使用 `task_process_report/screenshots/root-ide.png`，证明统一 IDE、Codex/Agent 和终端环境。
- 子任务只在各自 `reports/` 下保留一个运行截图：`0109-run.png`、`0110-run.png`、`0111-run.png`、`0112-run.png`。
- 子任务实际输出以 `reports/report.md` 和 `reports/report.json` 为准，截图只作为运行证明。

## 7. 恢复原则

如果会话中断，新的 Agent 应先读根目录状态和约束，再进入子任务：

1. `README.md`
2. `AGENTS.md`
3. `IMPLEMENTATION_PATH.md`
4. `task_status.md`
5. `task_process_report/README.md`
6. `task_process_report/methodology.md`
7. 对应子任务的 `README.md`、`AGENTS.md`、`docs/execution_route.md`

根目录不是 Go module，根目录统一测试命令是：

```powershell
go test ./0109/... ./0110/... ./0111/... ./0112/...
```

从根目录运行子任务时，代码路径和数据路径都要带子任务目录前缀。
