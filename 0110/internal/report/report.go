package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/RichardZoro/exam/0110/internal/eval"
	"github.com/RichardZoro/exam/0110/internal/taxonomy"
)

type JSONReport struct {
	Project    string        `json:"project"`
	Taxonomy   []TaxonomyRow `json:"taxonomy"`
	Analysis   eval.Analysis `json:"analysis"`
	Highlights []string      `json:"highlights"`
	Notes      []string      `json:"notes"`
}

type TaxonomyRow struct {
	Category    string `json:"category"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
}

func BuildJSON(analysis eval.Analysis) JSONReport {
	rows := make([]TaxonomyRow, 0, len(taxonomy.Definitions))
	for _, def := range taxonomy.Definitions {
		rows = append(rows, TaxonomyRow{
			Category:    string(def.Category),
			Severity:    string(def.Severity),
			Description: def.Description,
		})
	}
	highlights := []string{
		fmt.Sprintf("共检测 %d 条回复，命中幻觉 %d 条，未命中 %d 条。", analysis.Summary.Total, analysis.Summary.ActualPos, analysis.Summary.ActualNeg),
		fmt.Sprintf("precision=%.2f, recall=%.2f, F1=%.2f, accuracy=%.2f。", analysis.Summary.Precision, analysis.Summary.Recall, analysis.Summary.F1, analysis.Summary.Accuracy),
	}
	notes := []string{
		"本版本使用 mock/离线规则检测，不依赖外部 LLM 或真实 API。",
		"类型优先级按政策编造、政策偏差、参数编造、能力越界、信息编造、优惠编造、安全误导、信息遗漏排序。",
	}
	return JSONReport{
		Project:    "0110 客服回复幻觉检测",
		Taxonomy:   rows,
		Analysis:   analysis,
		Highlights: highlights,
		Notes:      notes,
	}
}

func WriteJSON(path string, rep JSONReport) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func BuildMarkdown(rep JSONReport) string {
	var b strings.Builder
	b.WriteString("# 0110 客服回复幻觉检测报告\n\n")
	b.WriteString("## 结论\n\n")
	b.WriteString(fmt.Sprintf("- 共 %d 条回复，命中幻觉 %d 条，未命中 %d 条。\n", rep.Analysis.Summary.Total, rep.Analysis.Summary.ActualPos, rep.Analysis.Summary.ActualNeg))
	b.WriteString(fmt.Sprintf("- precision %.2f，recall %.2f，F1 %.2f，accuracy %.2f。\n\n", rep.Analysis.Summary.Precision, rep.Analysis.Summary.Recall, rep.Analysis.Summary.F1, rep.Analysis.Summary.Accuracy))

	b.WriteString("## 幻觉分类\n\n")
	for _, row := range rep.Taxonomy {
		b.WriteString(fmt.Sprintf("- %s [%s]: %s\n", row.Category, row.Severity, row.Description))
	}
	b.WriteString("\n## 结果摘要\n\n")
	b.WriteString("| ID | 预测 | 真实 | 类型 | 证据 |\n")
	b.WriteString("| --- | --- | --- | --- | --- |\n")
	for _, c := range rep.Analysis.Comparisons {
		pred := "否"
		if c.Predicted.IsHallucination {
			pred = "是"
		}
		gt := "否"
		gtType := "-"
		if c.Actual.IsHallucination {
			gt = "是"
			if c.Actual.HallucinationType != nil {
				gtType = *c.Actual.HallucinationType
			}
		}
		evidence := "-"
		if len(c.Predicted.Findings) > 0 {
			evidence = strings.Join(c.Predicted.Findings[0].Evidence, "；")
		}
		b.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n", c.ID, pred, gt, gtType, escapePipe(evidence)))
	}

	b.WriteString("\n## 误判分析\n\n")
	if len(rep.Analysis.Mismatches) == 0 {
		b.WriteString("- 未发现误报或漏报。\n")
	} else {
		for _, c := range rep.Analysis.Mismatches {
			b.WriteString(fmt.Sprintf("- %s: %s\n", c.ID, c.Misclassified))
		}
	}
	return b.String()
}

func WriteMarkdown(path string, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func escapePipe(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
