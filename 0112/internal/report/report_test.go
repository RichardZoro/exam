package report

import (
	"strings"
	"testing"

	"github.com/RichardZoro/exam/0112/internal/detector"
)

func TestBuildMarkdownIncludesSummary(t *testing.T) {
	r := JSONReport{
		Mode:            "mock-offline-rules",
		TotalArticles:   1,
		ProblemArticles: 1,
		IssueCount:      1,
		Distribution:    map[string]int{string(detector.IssueOutdated): 1},
		IssueDefinitions: []IssueDefinition{{
			Type: string(detector.IssueOutdated), Name: "内容过时", Impact: "影响测试",
		}},
		PriorityActions: []PriorityAction{{
			Priority: 1, Severity: "high", Action: "修改", ArticleIDs: []string{"KB001"}, Title: "测试问题", Recommendation: "修复",
		}},
		Issues: []detector.Issue{{
			Priority: 1, TypeName: "内容过时", Severity: "high", ArticleIDs: []string{"KB001"}, Recommendation: "修复",
			Evidence: []detector.Evidence{{ArticleID: "KB001", Quote: "旧规则", Expected: "新规则"}},
		}},
	}

	md := BuildMarkdown(r)
	for _, want := range []string{"知识库条目质量治理报告", "问题分布", "KB001", "离线规则"} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}
}
