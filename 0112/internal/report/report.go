package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/RichardZoro/exam/0112/internal/detector"
)

type JSONReport struct {
	GeneratedAt      string            `json:"generated_at"`
	Mode             string            `json:"mode"`
	TotalArticles    int               `json:"total_articles"`
	ProblemArticles  int               `json:"problem_articles"`
	IssueCount       int               `json:"issue_count"`
	Distribution     map[string]int    `json:"distribution"`
	IssueDefinitions []IssueDefinition `json:"issue_definitions"`
	PriorityActions  []PriorityAction  `json:"priority_actions"`
	Issues           []detector.Issue  `json:"issues"`
}

type IssueDefinition struct {
	Type   string `json:"type"`
	Name   string `json:"name"`
	Impact string `json:"impact"`
}

type PriorityAction struct {
	Priority       int      `json:"priority"`
	Severity       string   `json:"severity"`
	Action         string   `json:"action"`
	ArticleIDs     []string `json:"article_ids,omitempty"`
	Title          string   `json:"title"`
	Recommendation string   `json:"recommendation"`
}

func WriteAll(result detector.Result, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create report dir: %w", err)
	}

	jsonReport := BuildJSON(result)
	if err := writeJSON(filepath.Join(outDir, "report.json"), jsonReport); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "report.md"), []byte(BuildMarkdown(jsonReport)), 0o644); err != nil {
		return fmt.Errorf("write markdown report: %w", err)
	}
	return nil
}

func BuildJSON(result detector.Result) JSONReport {
	priorityActions := make([]PriorityAction, 0, min(10, len(result.Issues)))
	for _, issue := range result.Issues {
		if len(priorityActions) >= 10 {
			break
		}
		priorityActions = append(priorityActions, PriorityAction{
			Priority:       issue.Priority,
			Severity:       issue.Severity,
			Action:         issue.Action,
			ArticleIDs:     issue.ArticleIDs,
			Title:          issue.Title,
			Recommendation: issue.Recommendation,
		})
	}

	return JSONReport{
		GeneratedAt:      time.Now().Format(time.RFC3339),
		Mode:             "mock-offline-rules",
		TotalArticles:    result.TotalArticles,
		ProblemArticles:  result.ProblemArticles,
		IssueCount:       len(result.Issues),
		Distribution:     result.Distribution,
		IssueDefinitions: Definitions(),
		PriorityActions:  priorityActions,
		Issues:           result.Issues,
	}
}

func BuildMarkdown(r JSONReport) string {
	var b strings.Builder
	b.WriteString("# 知识库条目质量治理报告\n\n")
	b.WriteString(fmt.Sprintf("- 扫描模式：%s（mock/确定性离线规则，无联网 LLM 调用）\n", r.Mode))
	b.WriteString(fmt.Sprintf("- 扫描条目数：%d\n", r.TotalArticles))
	b.WriteString(fmt.Sprintf("- 问题条目数：%d\n", r.ProblemArticles))
	b.WriteString(fmt.Sprintf("- 问题总数：%d\n\n", r.IssueCount))

	b.WriteString("## 问题分类体系\n\n")
	for _, def := range r.IssueDefinitions {
		b.WriteString(fmt.Sprintf("- %s：%s\n", def.Name, def.Impact))
	}
	b.WriteString("\n")

	b.WriteString("## 问题分布\n\n")
	b.WriteString("| 类型 | 数量 |\n| --- | ---: |\n")
	for _, key := range sortedKeys(r.Distribution) {
		b.WriteString(fmt.Sprintf("| %s | %d |\n", detector.TypeName(detector.IssueType(key)), r.Distribution[key]))
	}
	b.WriteString("\n")

	b.WriteString("## 优先处理动作\n\n")
	b.WriteString("| 优先级 | 严重度 | 动作 | 条目 | 问题 | 建议 |\n| ---: | --- | --- | --- | --- | --- |\n")
	for _, action := range r.PriorityActions {
		b.WriteString(fmt.Sprintf("| P%d | %s | %s | %s | %s | %s |\n",
			action.Priority,
			action.Severity,
			action.Action,
			strings.Join(action.ArticleIDs, ", "),
			escapePipes(action.Title),
			escapePipes(action.Recommendation),
		))
	}
	b.WriteString("\n")

	b.WriteString("## 关键问题清单\n\n")
	b.WriteString("| 优先级 | 类型 | 严重度 | 条目 | 证据 | 治理建议 |\n| ---: | --- | --- | --- | --- | --- |\n")
	for _, issue := range r.Issues {
		b.WriteString(fmt.Sprintf("| P%d | %s | %s | %s | %s | %s |\n",
			issue.Priority,
			issue.TypeName,
			issue.Severity,
			strings.Join(issue.ArticleIDs, ", "),
			escapePipes(evidenceSummary(issue.Evidence)),
			escapePipes(issue.Recommendation),
		))
	}

	b.WriteString("\n## 业务侧结论\n\n")
	b.WriteString("优先修复支付、退货、发票、物流、会员和优惠券中与当前规则冲突的条目；重复问题应合并为单一标准答案；空答案和邮件客服 SLA 覆盖缺口需要新增或补全，避免机器人无答复或错答。\n")
	return b.String()
}

func Definitions() []IssueDefinition {
	return []IssueDefinition{
		{Type: string(detector.IssueOutdated), Name: detector.TypeName(detector.IssueOutdated), Impact: "内容与当前业务规则不一致，会导致机器人输出错误政策。"},
		{Type: string(detector.IssueRuleConflict), Name: detector.TypeName(detector.IssueRuleConflict), Impact: "相同或相近问题存在冲突答案，检索命中不稳定。"},
		{Type: string(detector.IssueDuplicate), Name: detector.TypeName(detector.IssueDuplicate), Impact: "重复条目增加维护成本，并可能覆盖正确答案。"},
		{Type: string(detector.IssueCoverageGap), Name: detector.TypeName(detector.IssueCoverageGap), Impact: "业务规则或高频问题没有可用 FAQ，机器人会无答复或转人工。"},
		{Type: string(detector.IssueVague), Name: detector.TypeName(detector.IssueVague), Impact: "回答缺少可执行信息，用户仍需二次追问。"},
		{Type: string(detector.IssueIncompleteSteps), Name: detector.TypeName(detector.IssueIncompleteSteps), Impact: "缺少路径、条件或限制说明，用户难以完成操作。"},
		{Type: string(detector.IssueRiskyWording), Name: detector.TypeName(detector.IssueRiskyWording), Impact: "绝对化或过度承诺表达容易引发客诉。"},
	}
}

func writeJSON(path string, r JSONReport) error {
	raw, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json report: %w", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("write json report: %w", err)
	}
	return nil
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func evidenceSummary(evidence []detector.Evidence) string {
	if len(evidence) == 0 {
		return ""
	}
	first := evidence[0]
	if first.ArticleID == "" {
		return first.Quote + "；应为：" + first.Expected
	}
	return fmt.Sprintf("%s：%s；应为：%s", first.ArticleID, first.Quote, first.Expected)
}

func escapePipes(s string) string {
	return strings.ReplaceAll(s, "|", "\\|")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
