# 题目总览与执行说明

本仓库包含 4 个独立考试题目，均使用 Go 实现，目录之间互不依赖。

## 总体流程

先看整体流程，再看各子任务：

1. [根目录执行指南](AGENTS.md)
2. [整体实现路径](IMPLEMENTATION_PATH.md)
3. [整体任务完成流程报告](task_process_report/README.md)
4. [Codex 执行方法论补充](task_process_report/methodology.md)
5. [截图目录说明](task_process_report/screenshots/README.md)
6. 各子任务的 `README.md`
7. 各子任务目录下的 `AGENTS.md`
8. 各子任务目录下的 `docs/task_description.md`

## task_process_report

这个目录用于汇总整个仓库的完成流程、方法说明和截图约定。

- [整体任务完成流程报告](task_process_report/README.md)
- [Codex 执行方法论补充](task_process_report/methodology.md)
- [截图目录说明](task_process_report/screenshots/README.md)

## 子任务索引

| 目录 | 任务 | README |
| --- | --- | --- |
| [0109](0109/) | 自动回复质量评估流水线 | [0109/README.md](0109/README.md) |
| [0110](0110/) | 客服回复幻觉检测 | [0110/README.md](0110/README.md) |
| [0111](0111/) | 客服工单趋势分析 | [0111/README.md](0111/README.md) |
| [0112](0112/) | 知识库条目质量治理 | [0112/README.md](0112/README.md) |

## 统一执行方式

- 实现语言：Go
- 每个任务目录独立完成，并通过根目录 `go.work` 统一纳入 Go workspace
- 产出：
  - `README.md`
  - `reports/report.md`
  - `reports/report.json`
  - `reports/*-run.png`
  - 测试文件
- 根目录开发环境截图统一使用：[`task_process_report/screenshots/root-ide.png`](task_process_report/screenshots/root-ide.png)
- 子任务运行截图统一保存在各自 `reports/` 目录，例如 `0109/reports/0109-run.png`
- 子任务实际输出文件为 `reports/report.md` 和 `reports/report.json`，截图只作为开发环境和运行结果证明

## Go Workspace

根目录提供 `go.work`，统一管理 4 个独立子模块：

```text
./0109
./0110
./0111
./0112
```

从根目录打开项目时，Go 工具链和 IDE 应识别这 4 个模块。根目录不是单独的 Go module，因此不要在根目录执行 `go test ./...`。如需从根目录一次性测试全部子任务，请执行：

```powershell
go test ./0109/... ./0110/... ./0111/... ./0112/...
```

如需从根目录直接运行某个子任务，命令中的代码路径和数据路径都需要带上子任务目录前缀：

```powershell
go run ./0109/cmd/task0109 -input 0109/data/task3_auto_replies.json -refs 0109/data/task3_human_ref.json -out 0109/reports
go run ./0110/cmd/task0110 -input 0110/data/task4_replies.json -truth 0110/data/task4_ground_truth.json -out 0110/reports
go run ./0111/cmd/task0111 -input 0111/data/task5_tickets.json -out 0111/reports
go run ./0112/cmd/task0112 -input 0112/data/task6_kb_articles.json -context 0112/docs/task6_business_context.md -out 0112/reports
```

## 其它说明

- `AGENTS.md` 是所有 AI Agent 的统一执行规范。
- `CLAUDE.md` 和 `CODEX.md` 作为对应入口文件，均指向根目录规范。
- `IMPLEMENTATION_PATH.md` 汇总了四个任务的实现方法。
- `task_process_report/` 用于存放整体流程报告与截图说明。
- GitHub 地址：<https://github.com/RichardZoro/exam>
