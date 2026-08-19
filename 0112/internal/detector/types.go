package detector

import "github.com/RichardZoro/exam/0112/internal/rules"

type IssueType string

const (
	IssueOutdated        IssueType = "outdated_content"
	IssueRuleConflict    IssueType = "rule_conflict"
	IssueDuplicate       IssueType = "duplicate_or_near_duplicate"
	IssueCoverageGap     IssueType = "coverage_gap"
	IssueVague           IssueType = "vague_answer"
	IssueIncompleteSteps IssueType = "incomplete_steps"
	IssueRiskyWording    IssueType = "risky_wording"
)

type Evidence struct {
	ArticleID string `json:"article_id,omitempty"`
	Question  string `json:"question,omitempty"`
	Quote     string `json:"quote,omitempty"`
	Expected  string `json:"expected,omitempty"`
}

type Issue struct {
	ID             string     `json:"id"`
	Type           IssueType  `json:"type"`
	TypeName       string     `json:"type_name"`
	Severity       string     `json:"severity"`
	Priority       int        `json:"priority"`
	ArticleIDs     []string   `json:"article_ids,omitempty"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Evidence       []Evidence `json:"evidence"`
	Action         string     `json:"action"`
	Recommendation string     `json:"recommendation"`
}

type Result struct {
	TotalArticles   int            `json:"total_articles"`
	ProblemArticles int            `json:"problem_articles"`
	RuleSet         rules.RuleSet  `json:"rule_set"`
	Issues          []Issue        `json:"issues"`
	Distribution    map[string]int `json:"distribution"`
}

func TypeName(t IssueType) string {
	switch t {
	case IssueOutdated:
		return "内容过时"
	case IssueRuleConflict:
		return "规则冲突"
	case IssueDuplicate:
		return "重复或高度相似"
	case IssueCoverageGap:
		return "覆盖缺失"
	case IssueVague:
		return "回答模糊"
	case IssueIncompleteSteps:
		return "步骤不完整"
	case IssueRiskyWording:
		return "高风险表述"
	default:
		return string(t)
	}
}
