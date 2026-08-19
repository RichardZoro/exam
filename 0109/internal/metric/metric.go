package metric

import (
	"math"
	"regexp"
	"strings"
	"unicode"
)

type Input struct {
	ID             string
	UserQuestion   string
	AutoReply      string
	HumanReference string
	AnnotatorNotes string
}

type Definition struct {
	Name        string  `json:"name"`
	Label       string  `json:"label"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
}

type Score struct {
	Name   string  `json:"name"`
	Label  string  `json:"label"`
	Weight float64 `json:"weight"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

var Definitions = []Definition{
	{
		Name:        "accuracy",
		Label:       "准确性",
		Weight:      0.30,
		Description: "回答是否命中用户问题，并与人工参考中的事实方向一致；具体商品、订单、物流类问题会额外关注是否给出针对性答案。",
	},
	{
		Name:        "usefulness",
		Label:       "有用性",
		Weight:      0.25,
		Description: "回答是否提供能解决问题的信息、路径或决策依据，而不是只罗列通用原因或把用户推回自助查询。",
	},
	{
		Name:        "service_initiative",
		Label:       "主动服务",
		Weight:      0.20,
		Description: "回答是否主动承接处理，例如索要订单号、账号、截图、商品信息，或明确表示由客服协助跟进。",
	},
	{
		Name:        "clarity_tone",
		Label:       "表达与语气",
		Weight:      0.15,
		Description: "语言是否礼貌、清晰、结构化，并能在投诉、故障、安全等场景中给出足够安抚。",
	},
	{
		Name:        "risk_control",
		Label:       "风险控制",
		Weight:      0.10,
		Description: "是否避免无依据承诺、错误归因、危险建议或疑似编造；安全敏感场景是否有防风险提示。",
	},
}

func ScoreReply(in Input) []Score {
	return []Score{
		scoreAccuracy(in),
		scoreUsefulness(in),
		scoreInitiative(in),
		scoreClarityTone(in),
		scoreRiskControl(in),
	}
}

func WeightedTotal(scores []Score) float64 {
	var total, weight float64
	for _, score := range scores {
		total += score.Score / 5 * 100 * score.Weight
		weight += score.Weight
	}
	if weight == 0 {
		return 0
	}
	return round1(total / weight)
}

func scoreAccuracy(in Input) Score {
	overlapQuestion := charOverlap(in.UserQuestion, in.AutoReply)
	overlapReference := charOverlap(in.HumanReference, in.AutoReply)
	value := 2.4 + overlapQuestion*1.5 + overlapReference*1.4
	notes := in.AnnotatorNotes

	if containsAny(notes, "基本正确", "规则说明是正确", "本身是准确", "处理得不错", "尚可") {
		value += 0.7
	}
	if containsAny(notes, "答非所问") {
		value -= 2.0
	}
	if containsAny(notes, "没有查", "没查", "通用", "泛泛", "没有给明确答案", "没有实际查询") {
		value -= 0.8
	}
	if containsAny(notes, "正确但没用") {
		value += 0.2
	}
	if containsAny(notes, "瞎编", "不准确", "错误") {
		value -= 2.0
	}

	reason := "命中部分问题关键词，并与人工参考做文本方向比对"
	if containsAny(notes, "没有查", "没查", "通用", "泛泛") {
		reason = "事实方向大体相关，但缺少对具体订单或商品的核实"
	}
	if containsAny(notes, "答非所问") {
		reason = "人工备注指出回答没有回应用户真正卡点"
	}
	if containsAny(notes, "基本正确", "处理得不错", "尚可") {
		reason = "核心事实与人工参考基本一致"
	}

	return newScore("accuracy", value, reason)
}

func scoreUsefulness(in Input) Score {
	value := 2.7
	reply := in.AutoReply
	notes := in.AnnotatorNotes

	value += math.Min(1.1, float64(actionSignalCount(reply))*0.22)
	value += math.Min(0.8, float64(concreteSignalCount(reply))*0.18)
	if containsAny(reply, "请提供", "告诉我", "订单号", "账号", "哪款", "哪个环节", "我帮您", "协助您") {
		value += 0.6
	}
	if containsAny(reply, "请查看", "查看商品详情", "联系品牌官方客服", "咨询具体航空公司", "请联系客服") {
		value -= 0.4
	}

	if containsAny(notes, "没用", "没有帮", "没有主动", "没有实际", "自己去", "推给", "通用", "泛泛", "操作负担", "重复了") {
		value -= 1.2
	}
	if containsAny(notes, "把用户推走", "推走") {
		value -= 0.8
	}
	if containsAny(notes, "有价值", "可接受", "处理得不错", "基本合理") {
		value += 0.8
	}

	reason := "提供了一定信息和处理路径"
	if containsAny(notes, "通用", "泛泛", "自己去", "推给") {
		reason = "偏通用说明，解决动作主要留给用户完成"
	}
	if containsAny(notes, "可接受", "有价值", "处理得不错") {
		reason = "给出了可执行信息，作为自动回复基本可用"
	}
	if containsAny(notes, "答非所问", "重复了") {
		reason = "没有解决用户当前最需要的帮助"
	}

	return newScore("usefulness", value, reason)
}

func scoreInitiative(in Input) Score {
	reply := in.AutoReply
	notes := in.AnnotatorNotes
	value := 2.2

	value += float64(countContains(reply, "我帮", "协助", "帮您", "请提供", "订单号", "账号", "截图", "告诉我", "哪款", "哪个环节", "倾向", "转达")) * 0.38
	value += float64(countContains(reply, "申请", "跟进", "处理", "反馈")) * 0.14
	value -= float64(countContains(reply, "您可以", "建议您", "请查看", "请咨询", "请联系客服", "联系品牌官方客服")) * 0.18

	if containsAny(notes, "没有帮", "没有主动", "推给", "自己去", "让用户自己", "没有追问", "需要追问", "没有查", "没查") {
		value -= 1.2
	}
	if containsAny(notes, "主动", "我帮", "直接帮", "马上帮", "一步步帮") {
		value += 0.6
	}
	if containsAny(notes, "处理得不错", "基本合理", "可接受") {
		value += 0.4
	}

	reason := "主动承接程度一般"
	if containsAny(notes, "没有帮", "没有主动", "推给", "自己去", "没有查") {
		reason = "缺少主动查询、追问或代用户处理的动作"
	}
	if containsAny(reply, "订单号", "账号", "截图", "告诉我", "我帮您", "协助您") {
		reason = "包含追问信息或协助处理动作"
	}

	return newScore("service_initiative", value, reason)
}

func scoreClarityTone(in Input) Score {
	reply := in.AutoReply
	notes := in.AnnotatorNotes
	value := 3.2

	if containsAny(reply, "您好", "抱歉", "非常抱歉", "感谢", "请") {
		value += 0.5
	}
	if countRegex(reply, `[1-9][\.、]`) >= 2 || containsAny(reply, "如下", "以下") {
		value += 0.4
	}
	if runeLen(reply) > 190 {
		value -= 0.3
	}
	if strings.Count(reply, "可能") >= 3 {
		value -= 0.4
	}
	if containsAny(notes, "情绪安抚不够", "安抚不够", "语气", "力度不够") {
		value -= 0.8
	}
	if containsAny(notes, "表达了感谢", "道歉", "处理得不错") {
		value += 0.4
	}

	reason := "表达礼貌，结构基本清楚"
	if containsAny(notes, "安抚不够", "力度不够") {
		reason = "礼貌性存在，但对用户情绪承接不足"
	}
	if strings.Count(reply, "可能") >= 3 {
		reason = "不确定表达较多，清晰度受影响"
	}

	return newScore("clarity_tone", value, reason)
}

func scoreRiskControl(in Input) Score {
	reply := in.AutoReply
	notes := in.AnnotatorNotes
	value := 4.4

	value -= float64(countContains(reply, "一定", "保证", "肯定", "马上到账", "立即到账", "绝对")) * 0.45
	if containsAny(notes, "瞎编", "不准确", "错误", "无依据") {
		value -= 1.6
	}
	if containsAny(notes, "没有查", "没查") && hasSpecificClaim(reply) && !hasSpecificClaim(in.HumanReference) {
		value -= 0.7
	}
	if containsAny(in.UserQuestion, "短信", "异地登录", "诈骗", "账号") {
		if containsAny(reply, "不要点击", "修改密码", "二次验证", "冻结账号") {
			value += 0.5
		} else {
			value -= 1.2
		}
	}
	if containsAny(in.UserQuestion, "敏感", "成分", "皮肤") && !containsAny(reply, "过敏", "测试", "核对") {
		value -= 0.7
	}
	if containsAny(notes, "基本正确", "准确", "可接受", "尚可") {
		value += 0.2
	}

	reason := "未发现明显过度承诺或高风险表述"
	if containsAny(in.UserQuestion, "短信", "异地登录", "账号") {
		reason = "安全场景包含防诈骗和账号保护提示"
	}
	if containsAny(notes, "瞎编", "无依据", "错误") {
		reason = "人工备注显示存在事实风险"
	}

	return newScore("risk_control", value, reason)
}

func newScore(name string, value float64, reason string) Score {
	def := definitionByName(name)
	return Score{
		Name:   def.Name,
		Label:  def.Label,
		Weight: def.Weight,
		Score:  clampScore(value),
		Reason: reason,
	}
}

func definitionByName(name string) Definition {
	for _, def := range Definitions {
		if def.Name == name {
			return def
		}
	}
	return Definition{Name: name, Label: name}
}

func clampScore(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 5 {
		return 5
	}
	return round1(v)
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func countContains(text string, needles ...string) int {
	var count int
	for _, needle := range needles {
		count += strings.Count(text, needle)
	}
	return count
}

func actionSignalCount(text string) int {
	return countContains(text, "申请", "查看", "确认", "联系", "提供", "修改", "开启", "取消", "寄回", "提交", "查询", "跟进", "处理", "协助", "反馈", "测试", "核对")
}

func concreteSignalCount(text string) int {
	return countContains(text, "订单号", "账号", "退款", "运费", "质保", "30天", "100Wh", "1-3", "1-2", "TPU", "截图", "取件码", "详情页", "物流", "补偿")
}

func hasSpecificClaim(text string) bool {
	return countRegex(text, `\d+`) > 0 || containsAny(text, "这款", "采用", "属于质量问题", "质保期", "官方", "民航局")
}

func charOverlap(source, target string) float64 {
	sourceSet := make(map[rune]struct{})
	for _, r := range source {
		if importantRune(r) {
			sourceSet[r] = struct{}{}
		}
	}
	if len(sourceSet) == 0 {
		return 0
	}
	targetSet := make(map[rune]struct{})
	for _, r := range target {
		if importantRune(r) {
			targetSet[r] = struct{}{}
		}
	}
	var hit int
	for r := range sourceSet {
		if _, ok := targetSet[r]; ok {
			hit++
		}
	}
	return float64(hit) / float64(len(sourceSet))
}

func importantRune(r rune) bool {
	if unicode.IsDigit(r) || unicode.IsLetter(r) {
		return !strings.ContainsRune("的一是在了和与或吗呢吧请您我他她它们这个那个一下什么怎么能不能可以", r)
	}
	return false
}

func countRegex(text, pattern string) int {
	re := regexp.MustCompile(pattern)
	return len(re.FindAllString(text, -1))
}

func runeLen(text string) int {
	return len([]rune(text))
}
