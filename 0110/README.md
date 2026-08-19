# 0110 客服回复幻觉检测

本目录实现了一个 mock/离线规则 Go CLI，用于检测 `data/task4_replies.json` 中 20 条客服回复是否存在幻觉，并使用 `data/task4_ground_truth.json` 验证检出率。

## 运行方式

在 `0110` 目录内执行：

```powershell
go run ./cmd/task0110 -input data/task4_replies.json -truth data/task4_ground_truth.json -out reports
```

如果当前工作目录是仓库根目录，则执行：

```powershell
go run ./0110/cmd/task0110 -input 0110/data/task4_replies.json -truth 0110/data/task4_ground_truth.json -out 0110/reports
```

执行后生成：

- `reports/report.md`
- `reports/report.json`
- `reports/0110-run.png`：人工保留的运行结果截图；实际数据输出以 `report.md` 和 `report.json` 为准。

当前 mock/离线规则检测结果：

- 总样本：20
- 人工标注幻觉：18
- 误报：0
- 漏检：1
- precision：1.00
- recall：0.94
- F1：0.97

## 交付物对应关系

| 题目要求 | 本目录对应内容 |
| --- | --- |
| README：幻觉分类定义、检测方法、检出率、AI 工具使用情况 | 当前 `README.md` |
| 开发工具截图 | 统一使用 `../task_process_report/screenshots/root-ide.png`，展示 IDE、Codex/Agent 和终端环境 |
| 运行结果截图 | `reports/0110-run.png`；本任务实际输出为 `reports/report.md` 和 `reports/report.json` |
| 线上地址或 GitHub 链接 | <https://github.com/RichardZoro/exam/tree/main/0110> |

## 幻觉分类定义

本任务使用 mock/离线规则检测，不依赖外部 LLM。检测逻辑围绕知识库和回复之间的可验证冲突，定义以下幻觉类型：

- 政策编造
- 政策偏差
- 参数编造
- 能力越界
- 信息编造
- 优惠编造
- 安全误导
- 信息遗漏

每条被标记的回复都会输出类型、严重程度、证据和判断理由。

## 检测方法

实现位于：

- `internal/data`：读取回复数据和人工标注。
- `internal/taxonomy`：定义幻觉类型、严重程度和说明。
- `internal/detector`：执行 mock/离线规则检测，输出证据和理由。
- `internal/eval`：与人工标注对比，计算误报、漏检、precision、recall、F1。
- `internal/report`：生成 Markdown 和 JSON 报告。
- `cmd/task0110`：CLI 入口。

检测规则优先寻找回复与知识库之间的直接冲突，例如知识库明确不支持某政策、无某功能或未给出某参数，而回复做了肯定承诺。

## 检出率与误判分析

本次检测误报为 0，说明规则整体较保守。漏检 1 条，原因是该 case 的错误更偏向细粒度政策偏差，当前规则没有覆盖到对应表达。后续可通过补充更多人工标注样本和细化规则模板改进召回率。

详细逐条结果见：

- `reports/report.md`
- `reports/report.json`

## AI 工具使用情况

本任务从需求拆解、设计审计、Go CLI 实现、测试修复到报告生成，均由 Codex 执行完成。

程序运行时不调用真实 LLM API，不需要 API Key，也不访问模型服务。题目中涉及 LLM API 的幻觉检测能力，统一采用 mock/离线规则在 Go 代码中模拟实现，因此默认离线可运行，检测结果可复现。

## 验证

```powershell
gofmt -w cmd internal
go test ./...
go run ./cmd/task0110 -input data/task4_replies.json -truth data/task4_ground_truth.json -out reports
```

以上验证命令默认在 `0110` 目录内执行；从仓库根目录执行测试时可使用 `go test ./0110/...`。
