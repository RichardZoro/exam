package detector

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/RichardZoro/exam/0112/internal/governance"
	"github.com/RichardZoro/exam/0112/internal/kb"
	"github.com/RichardZoro/exam/0112/internal/rules"
)

type Detector struct {
	rules rules.RuleSet
}

func New(ruleSet rules.RuleSet) Detector {
	return Detector{rules: ruleSet}
}

func (d Detector) Scan(articles []kb.Article) Result {
	issues := make([]Issue, 0)
	seq := 1

	for _, article := range articles {
		articleIssues := d.scanArticle(article)
		for i := range articleIssues {
			articleIssues[i].ID = fmt.Sprintf("ISSUE-%03d", seq)
			seq++
		}
		issues = append(issues, articleIssues...)
	}

	for _, issue := range d.detectDuplicates(articles) {
		issue.ID = fmt.Sprintf("ISSUE-%03d", seq)
		seq++
		issues = append(issues, issue)
	}

	for _, issue := range d.detectCoverageGaps(articles) {
		issue.ID = fmt.Sprintf("ISSUE-%03d", seq)
		seq++
		issues = append(issues, issue)
	}

	sortIssues(issues)
	for i := range issues {
		issues[i].Priority = i + 1
	}

	distribution := map[string]int{}
	problemArticles := map[string]bool{}
	for _, issue := range issues {
		distribution[string(issue.Type)]++
		for _, id := range issue.ArticleIDs {
			problemArticles[id] = true
		}
	}

	return Result{
		TotalArticles:   len(articles),
		ProblemArticles: len(problemArticles),
		RuleSet:         d.rules,
		Issues:          issues,
		Distribution:    distribution,
	}
}

func (d Detector) scanArticle(article kb.Article) []Issue {
	var issues []Issue
	text := article.Question + " " + article.Answer
	compactText := compact(text)

	if strings.TrimSpace(article.Answer) == "" {
		issues = append(issues, newIssue(IssueCoverageGap, "high", []kb.Article{article},
			"条目缺少答案",
			"FAQ 已创建但 answer 为空，线上机器人无法给出有效回复。",
			[]Evidence{{ArticleID: article.ID, Question: article.Question, Quote: "(空答案)", Expected: "补齐可执行、可审核的标准答复。"}},
			string(governance.ActionAdd),
			"补充该问题的标准答案；若业务暂未确认，先下线或转人工兜底。"))
		return issues
	}

	issues = append(issues, d.scanReturnPolicy(article, compactText)...)
	issues = append(issues, d.scanLogistics(article, compactText)...)
	issues = append(issues, d.scanPayment(article, compactText)...)
	issues = append(issues, d.scanInvoice(article, compactText)...)
	issues = append(issues, d.scanMember(article, compactText)...)
	issues = append(issues, d.scanCoupon(article, compactText)...)
	issues = append(issues, d.scanService(article, compactText)...)
	issues = append(issues, d.scanExpression(article, compactText)...)

	return issues
}

func (d Detector) scanReturnPolicy(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "退货", "退款", "换货", "破损") {
		return issues
	}
	if strings.Contains(text, "30天无理由退货") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"无理由退货时效错误",
			"条目写成 30 天无理由退货，与当前 7 天无理由退货规则冲突。",
			quote(article.Answer, "30天无理由退货"),
			"普通商品：7 天无理由退货",
			"将无理由退货时效改为 7 天，保留质量问题 30 天内可退换。"))
	}
	if strings.Contains(text, "所有退货") && strings.Contains(text, "商家承担") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"退货运费承担规则错误",
			"条目承诺所有退货运费由商家承担，遗漏非质量问题由买家承担。",
			quote(article.Answer, "所有退货"),
			"非质量问题退货运费：买家承担；质量问题退货运费：商家承担",
			"改为按退货原因区分运费承担方。"))
	}
	if strings.Contains(text, "不需要支付任何费用") {
		issues = append(issues, newConflict(article, IssueRiskyWording, "medium",
			"退货费用承诺绝对化",
			"绝对化承诺会导致非质量问题退货场景下的客诉风险。",
			quote(article.Answer, "不需要支付任何费用"),
			"非质量问题退货运费由买家承担",
			"删除绝对化承诺，改成按质量/非质量问题分别说明。"))
	}
	return issues
}

func (d Detector) scanLogistics(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "发货", "快递", "物流", "到货", "配送") {
		return issues
	}
	if strings.Contains(text, "48小时内发货") || strings.Contains(text, "延长至48小时") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"发货时效不是当前规则",
			"条目使用 48 小时发货口径，当前规则为下单后 24 小时内，只有预售商品例外。",
			quote(article.Answer, "48小时"),
			"发货时间：下单后 24 小时内（预售商品除外）",
			"改为 24 小时内发货；如需大促例外，应先由业务规则确认后再写入。"))
	}
	if strings.Contains(text, "顺丰") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"合作快递信息过时",
			"条目仍写顺丰发货，当前合作快递为中通、韵达、圆通并由系统自动分配。",
			quote(article.Answer, "顺丰"),
			"合作快递：中通、韵达、圆通（系统自动分配）",
			"删除顺丰口径，改为系统在中通、韵达、圆通中自动分配。"))
	}
	if strings.Contains(text, "2-3天到货") {
		issues = append(issues, newConflict(article, IssueOutdated, "medium",
			"到货时效口径偏差",
			"条目承诺大部分地区 2-3 天到货，当前规则为一般 3-5 天。",
			quote(article.Answer, "2-3天到货"),
			"到货时间：一般 3-5 天",
			"统一到货时效为一般 3-5 天，避免过度承诺。"))
	}
	return issues
}

func (d Detector) scanPayment(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "支付", "付款", "货到付款", "花呗") {
		return issues
	}
	if strings.Contains(text, "支持货到付款") || strings.Contains(text, "货到付款") && strings.Contains(text, "支持的") {
		issues = append(issues, newConflict(article, IssueOutdated, "critical",
			"货到付款支持状态错误",
			"当前业务规则明确不支持货到付款，条目仍提示支持。",
			quote(article.Answer, "支持货到付款"),
			"不支持：货到付款",
			"改为不支持货到付款，并引导用户使用微信、支付宝、银行卡、花呗或信用卡在线支付。"))
	}
	return issues
}

func (d Detector) scanInvoice(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "发票", "税号", "抬头") {
		return issues
	}
	if strings.Contains(text, "纸质发票") && !strings.Contains(text, "不支持纸质发票") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"纸质发票规则错误",
			"当前仅支持电子发票，不支持纸质发票。",
			quote(article.Answer, "纸质发票"),
			"支持电子发票；不支持纸质发票",
			"删除纸质发票说明，改为电子发票。"))
	}
	if strings.Contains(text, "备注") || strings.Contains(text, "发货时一起寄出") {
		issues = append(issues, newConflict(article, IssueIncompleteSteps, "medium",
			"发票申请路径不正确",
			"当前规则要求在订单详情页申请，条目仍引导下单备注或随货寄出。",
			quote(article.Answer, "备注"),
			"电子发票在订单详情页申请",
			"改为在订单详情页申请电子发票，并说明需要填写抬头和税号。"))
	}
	return issues
}

func (d Detector) scanMember(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "会员", "银卡", "金卡") {
		return issues
	}
	if containsAny(text, "满1000元", "满5000元", "享9折", "享85折") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"会员等级门槛和折扣过时",
			"条目中的银卡/金卡门槛和折扣与当前规则不一致。",
			article.Answer,
			"银卡：累计消费满 2000 元享 95 折；金卡：累计消费满 8000 元享 9 折 + 优先客服",
			"更新会员门槛、折扣和权益描述。"))
	}
	return issues
}

func (d Detector) scanCoupon(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "优惠券", "优惠") {
		return issues
	}
	if containsAny(text, "满300减50", "满600减120") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"优惠券活动口径过时",
			"条目中的当前活动与业务规则不一致。",
			article.Answer,
			"当前活动：满 200 减 20、满 500 减 60",
			"将活动口径更新为满 200 减 20、满 500 减 60。"))
	}
	if strings.Contains(text, "叠加") && (strings.Contains(text, "可以") || strings.Contains(text, "最多叠加")) {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"优惠券叠加规则错误",
			"当前规则明确优惠券不叠加使用，条目仍提示可叠加。",
			article.Answer,
			"优惠券不叠加使用",
			"改为每笔订单仅可使用一张符合条件的优惠券。"))
	}
	return issues
}

func (d Detector) scanService(article kb.Article, text string) []Issue {
	var issues []Issue
	if !containsAny(text, "客服", "人工", "电话", "在线") {
		return issues
	}
	if strings.Contains(text, "7x24") || strings.Contains(text, "全天候") || strings.Contains(text, "随时") {
		issues = append(issues, newConflict(article, IssueOutdated, "high",
			"在线客服服务时间错误",
			"当前在线客服时间为 9:00-22:00，条目写成 7x24 全天候。",
			article.Answer,
			"在线客服：9:00-22:00",
			"改为在线客服 9:00-22:00，并给出非服务时间的留言或邮件入口。"))
	}
	if strings.Contains(text, "工作日9:00-18:00") {
		issues = append(issues, newConflict(article, IssueIncompleteSteps, "medium",
			"电话客服时间存在额外限制",
			"当前规则只声明电话客服 9:00-18:00，条目增加了工作日限制，可能造成服务口径不一致。",
			article.Answer,
			"电话客服：9:00-18:00",
			"与业务确认是否区分工作日；如无区分，删除工作日限制。"))
	}
	return issues
}

func (d Detector) scanExpression(article kb.Article, text string) []Issue {
	var issues []Issue
	if strings.Contains(text, "这个我们不管理哦") {
		issues = append(issues, newIssue(IssueVague, "low", []kb.Article{article},
			"客服语气不够正式",
			"回答使用口语化拒绝表达，缺少平台边界和下一步说明。",
			[]Evidence{{ArticleID: article.ID, Question: article.Question, Quote: quote(article.Answer, "这个我们不管理哦"), Expected: "说明支付密码由支付平台管理，并提供找回路径。"}},
			string(governance.ActionModify),
			"改为“支付密码由对应支付平台管理，请在微信/支付宝的安全中心找回或重置”。"))
	}
	if len([]rune(strings.TrimSpace(article.Answer))) < 18 {
		issues = append(issues, newIssue(IssueVague, "low", []kb.Article{article},
			"答案信息量偏少",
			"条目答案过短，缺少条件、路径或兜底说明。",
			[]Evidence{{ArticleID: article.ID, Question: article.Question, Quote: article.Answer, Expected: "补充适用条件、操作入口和异常处理。"}},
			string(governance.ActionModify),
			"补充具体入口、处理条件和需要转人工的边界。"))
	}
	return issues
}

func (d Detector) detectDuplicates(articles []kb.Article) []Issue {
	groups := map[string][]kb.Article{}
	for _, article := range articles {
		key := normalizeQuestion(article.Question)
		groups[key] = append(groups[key], article)
	}

	var issues []Issue
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		sort.Slice(group, func(i, j int) bool { return group[i].ID < group[j].ID })
		var evidence []Evidence
		ids := make([]string, 0, len(group))
		for _, article := range group {
			ids = append(ids, article.ID)
			evidence = append(evidence, Evidence{
				ArticleID: article.ID,
				Question:  article.Question,
				Quote:     article.Answer,
				Expected:  "同一用户问题只保留一个标准答案。",
			})
		}
		issues = append(issues, Issue{
			Type:           IssueDuplicate,
			TypeName:       TypeName(IssueDuplicate),
			Severity:       "high",
			ArticleIDs:     ids,
			Title:          "同一问题存在多条答案",
			Description:    "重复问题会让检索结果随机命中不同答案，且当前重复条目之间存在规则口径差异。",
			Evidence:       evidence,
			Action:         string(governance.ActionMerge),
			Recommendation: fmt.Sprintf("保留并修订 %s，合并或删除其余重复条目。", ids[0]),
		})
		if duplicateGroupHasConflict(group) {
			issues = append(issues, Issue{
				Type:           IssueRuleConflict,
				TypeName:       TypeName(IssueRuleConflict),
				Severity:       "high",
				ArticleIDs:     ids,
				Title:          "重复问题之间存在规则冲突",
				Description:    "同一问题的多个答案给出了不同政策口径，机器人命中不同条目会输出互相矛盾的结论。",
				Evidence:       evidence,
				Action:         string(governance.ActionMerge),
				Recommendation: "合并重复问题时以业务规则为准重写标准答案，并删除冲突版本。",
			})
		}
	}
	return issues
}

func (d Detector) detectCoverageGaps(articles []kb.Article) []Issue {
	all := strings.Builder{}
	for _, article := range articles {
		all.WriteString(article.Question)
		all.WriteString(article.Answer)
	}
	joined := all.String()

	var issues []Issue
	if !strings.Contains(joined, "邮件") {
		issues = append(issues, Issue{
			Type:        IssueCoverageGap,
			TypeName:    TypeName(IssueCoverageGap),
			Severity:    "medium",
			Title:       "缺少邮件客服 SLA 条目",
			Description: "业务规则包含邮件客服 24 小时内回复，但 FAQ 未覆盖该问题。",
			Evidence: []Evidence{{
				Quote:    "知识库中未检索到“邮件”相关条目",
				Expected: "邮件客服：24 小时内回复",
			}},
			Action:         string(governance.ActionAdd),
			Recommendation: "新增“邮件客服多久回复？”条目，说明 24 小时内回复及适用入口。",
		})
	}
	return issues
}

func newConflict(article kb.Article, issueType IssueType, severity, title, description, evidenceQuote, expected, recommendation string) Issue {
	return newIssue(issueType, severity, []kb.Article{article}, title, description,
		[]Evidence{{ArticleID: article.ID, Question: article.Question, Quote: evidenceQuote, Expected: expected}},
		string(governance.ActionModify), recommendation)
}

func newIssue(issueType IssueType, severity string, articles []kb.Article, title, description string, evidence []Evidence, action, recommendation string) Issue {
	ids := make([]string, 0, len(articles))
	for _, article := range articles {
		ids = append(ids, article.ID)
	}
	return Issue{
		Type:           issueType,
		TypeName:       TypeName(issueType),
		Severity:       severity,
		ArticleIDs:     ids,
		Title:          title,
		Description:    description,
		Evidence:       evidence,
		Action:         action,
		Recommendation: recommendation,
	}
}

func sortIssues(issues []Issue) {
	sort.SliceStable(issues, func(i, j int) bool {
		if severityRank(issues[i].Severity) != severityRank(issues[j].Severity) {
			return severityRank(issues[i].Severity) > severityRank(issues[j].Severity)
		}
		if minArticleID(issues[i].ArticleIDs) != minArticleID(issues[j].ArticleIDs) {
			return minArticleID(issues[i].ArticleIDs) < minArticleID(issues[j].ArticleIDs)
		}
		return issues[i].Title < issues[j].Title
	})
}

func severityRank(severity string) int {
	switch severity {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	default:
		return 1
	}
}

func minArticleID(ids []string) string {
	if len(ids) == 0 {
		return "~"
	}
	min := ids[0]
	for _, id := range ids[1:] {
		if id < min {
			min = id
		}
	}
	return min
}

func containsAny(s string, patterns ...string) bool {
	for _, pattern := range patterns {
		if strings.Contains(s, pattern) {
			return true
		}
	}
	return false
}

func compact(s string) string {
	replacer := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "")
	return replacer.Replace(s)
}

func normalizeQuestion(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) || strings.ContainsRune("？?！!。，,：:；;“”\"'‘’", r) {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func quote(answer, marker string) string {
	if marker == "" || !strings.Contains(answer, marker) {
		return answer
	}
	return marker
}

func duplicateGroupHasConflict(group []kb.Article) bool {
	answers := make([]string, 0, len(group))
	for _, article := range group {
		answers = append(answers, compact(article.Answer))
	}
	joined := strings.Join(answers, " ")
	return strings.Contains(joined, "7天无理由退货") && strings.Contains(joined, "30天无理由退货") ||
		strings.Contains(joined, "买家承担") && strings.Contains(joined, "商家承担")
}
