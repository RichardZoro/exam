package detector

import (
	"testing"

	"github.com/RichardZoro/exam/0112/internal/kb"
	"github.com/RichardZoro/exam/0112/internal/rules"
)

func TestScanDetectsOutdatedAndDuplicateConflicts(t *testing.T) {
	articles := []kb.Article{
		{ID: "KB001", Question: "退货政策是什么？", Answer: "我们支持7天无理由退货，质量问题30天内可退换。非质量问题退货运费由买家承担。", Category: "退货政策"},
		{ID: "KB039", Question: "退货政策是什么？", Answer: "支持30天无理由退货，所有退货运费商家承担。", Category: "退货政策"},
		{ID: "KB008", Question: "可以货到付款吗？", Answer: "支持的，我们支持货到付款，快递员送到时直接付款即可。", Category: "支付"},
		{ID: "KB032", Question: "商品有保修吗？", Answer: "", Category: "售后"},
	}

	result := New(rules.Extract("7 天无理由退货\n30 天内可退换")).Scan(articles)

	assertIssueType(t, result, IssueOutdated)
	assertIssueType(t, result, IssueDuplicate)
	assertIssueType(t, result, IssueRuleConflict)
	assertIssueType(t, result, IssueCoverageGap)
	if result.ProblemArticles != 4 {
		t.Fatalf("ProblemArticles = %d, want 4", result.ProblemArticles)
	}
	if len(result.Issues) == 0 || result.Issues[0].Priority != 1 {
		t.Fatalf("issues were not prioritized: %+v", result.Issues)
	}
}

func TestScanDetectsIncompleteStepsAndVagueAnswer(t *testing.T) {
	articles := []kb.Article{
		{ID: "KB011", Question: "怎么申请发票？", Answer: "下单时在备注中填写发票抬头和税号，我们会在发货时一起寄出纸质发票。", Category: "发票"},
		{ID: "KB031", Question: "忘记支付密码怎么办？", Answer: "这个我们不管理哦，建议您联系对应的支付平台（微信/支付宝）找回密码。", Category: "支付"},
	}

	result := New(rules.Extract("支持电子发票\n不支持纸质发票")).Scan(articles)

	assertIssueType(t, result, IssueIncompleteSteps)
	assertIssueType(t, result, IssueVague)
}

func assertIssueType(t *testing.T, result Result, issueType IssueType) {
	t.Helper()
	for _, issue := range result.Issues {
		if issue.Type == issueType {
			return
		}
	}
	t.Fatalf("missing issue type %s in %+v", issueType, result.Issues)
}
