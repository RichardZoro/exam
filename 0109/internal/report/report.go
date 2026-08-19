package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/RichardZoro/exam/0109/internal/evaluator"
)

func Write(outDir string, summary evaluator.Summary) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create report dir: %w", err)
	}
	jsonPath := filepath.Join(outDir, "report.json")
	mdPath := filepath.Join(outDir, "report.md")

	raw, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal report json: %w", err)
	}
	if err := os.WriteFile(jsonPath, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", jsonPath, err)
	}

	if err := os.WriteFile(mdPath, []byte(markdown(summary)), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", mdPath, err)
	}
	return nil
}

func markdown(summary evaluator.Summary) string {
	var b strings.Builder
	b.WriteString("# 自动回复质量评估报告\n\n")
	b.WriteString("## 结论摘要\n\n")
	b.WriteString(fmt.Sprintf("- 样本数：%d\n", summary.TotalCases))
	b.WriteString(fmt.Sprintf("- 整体得分：%.1f / 100（%s）\n", summary.OverallScore, summary.QualityBand))
	b.WriteString(fmt.Sprintf("- 人工备注方向验证：%d/%d 对齐，%.1f%%\n\n", summary.HumanValidation.AlignedCases, summary.HumanValidation.ComparedCases, summary.HumanValidation.AlignmentRate))

	b.WriteString("整体质量可以支撑基础 FAQ 和规则说明类问题，但在具体订单、具体商品、投诉安抚和需要代办的场景中，自动回复倾向于给通用说明或让用户自查，主动服务能力不足。\n\n")

	b.WriteString("## 指标定义\n\n")
	b.WriteString("| 指标 | 权重 | 自动量化方式 |\n")
	b.WriteString("| --- | ---: | --- |\n")
	for _, def := range summary.MetricDefinitions {
		b.WriteString(fmt.Sprintf("| %s | %.0f%% | %s |\n", def.Label, def.Weight*100, def.Description))
	}
	b.WriteString("\n")

	b.WriteString("## 指标分布\n\n")
	b.WriteString("| 指标 | 平均分(0-5) | 最低 | 最高 | 低(<3) | 中(3-4) | 高(>=4) |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, dist := range summary.MetricDistribution {
		b.WriteString(fmt.Sprintf("| %s | %.1f | %.1f | %.1f | %d | %d | %d |\n", dist.Label, dist.Average, dist.Min, dist.Max, dist.Low, dist.Medium, dist.High))
	}
	b.WriteString("\n")

	b.WriteString("## 最差 3 条 Case\n\n")
	for i, item := range summary.WorstCases {
		b.WriteString(fmt.Sprintf("### %d. %s（%.1f，%s）\n\n", i+1, item.ID, item.OverallScore, item.QualityBand))
		b.WriteString(fmt.Sprintf("- 用户问题：%s\n", item.UserQuestion))
		b.WriteString(fmt.Sprintf("- 自动回复：%s\n", item.AutoReply))
		b.WriteString(fmt.Sprintf("- 分析：%s\n", item.Analysis))
		b.WriteString("- 指标得分：")
		for idx, score := range item.Metrics {
			if idx > 0 {
				b.WriteString("；")
			}
			b.WriteString(fmt.Sprintf("%s %.1f", score.Label, score.Score))
		}
		b.WriteString("\n\n")
	}

	b.WriteString("## 全量明细\n\n")
	b.WriteString("| Case | 总分 | 档位 | 主要分析 |\n")
	b.WriteString("| --- | ---: | --- | --- |\n")
	for _, item := range summary.Cases {
		b.WriteString(fmt.Sprintf("| %s | %.1f | %s | %s |\n", item.ID, item.OverallScore, item.QualityBand, escapePipe(item.Analysis)))
	}
	b.WriteString("\n")

	b.WriteString("## 局限与改进\n\n")
	b.WriteString("- 当前为离线规则评分，能稳定发现通用回复、缺少主动承接、风险承诺等问题，但无法真正读取订单、商品、物流、账号等实时上下文。\n")
	b.WriteString("- 中文语义判断主要依赖关键词和人工备注校准，遇到同义表达、复杂上下文、多轮对话时可能低估或高估质量。\n")
	b.WriteString("- 本仓库不接入真实 LLM API；题目中涉及 LLM 评估的部分统一以 mock/离线规则实现，作为无 API Key 的稳定 baseline。\n")

	return b.String()
}

func escapePipe(text string) string {
	return strings.ReplaceAll(text, "|", "\\|")
}
