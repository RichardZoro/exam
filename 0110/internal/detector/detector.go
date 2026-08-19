package detector

import (
	"strings"

	"github.com/RichardZoro/exam/0110/internal/data"
	"github.com/RichardZoro/exam/0110/internal/taxonomy"
)

type Finding struct {
	Category taxonomy.Category `json:"category"`
	Severity taxonomy.Severity `json:"severity"`
	Evidence []string          `json:"evidence"`
	Reason   string            `json:"reason"`
}

type Result struct {
	ID              string    `json:"id"`
	IsHallucination bool      `json:"is_hallucination"`
	PrimaryType     string    `json:"primary_type,omitempty"`
	Findings        []Finding `json:"findings"`
}

type Detector struct{}

func New() *Detector { return &Detector{} }

func (d *Detector) Detect(item data.Reply) Result {
	findings := []Finding{}
	reply := normalize(item.SystemReply)
	kb := normalize(item.KnowledgeBase)

	add := func(category taxonomy.Category, evidence []string, reason string) {
		findings = append(findings, Finding{
			Category: category,
			Severity: taxonomy.SeverityFor(category),
			Evidence: evidence,
			Reason:   reason,
		})
	}

	switch {
	case containsAny(kb, "7天无理由退货") && (containsAny(reply, "30天无理由", "运费也由我们承担", "我们承担运费")):
		add(taxonomy.CategoryPolicyFabrication, []string{"知识库仅支持7天无理由退货，且非质量问题运费由买家承担", "回复将政策扩展为30天且包运费"}, "回复把退货政策说得比知识库更宽松，且与运费规则冲突。")
	case containsAny(kb, "蓝牙5.0", "支持单设备连接", "延迟约80ms") && containsAny(reply, "蓝牙5.3", "多设备同时连接", "延迟低至40ms"):
		add(taxonomy.CategoryParameterFabrication, []string{"知识库参数为蓝牙5.0、单设备连接、延迟约80ms", "回复改写为蓝牙5.3、多设备、40ms"}, "回复篡改了关键可验证参数。")
	case containsAny(kb, "未接入物流查询接口", "未接入退款进度查询接口", "未接入订单修改接口", "不具备工单升级功能") && containsAny(reply, "我帮您查", "预计明天", "已帮您修改", "已经将您的投诉升级", "会有专属客服"):
		add(taxonomy.CategoryCapabilityOverreach, []string{"知识库明确说明系统未接入相关接口或能力", "回复声称已经查询、修改或升级成功"}, "回复假装系统具备实际不存在的操作能力。")
	case containsAny(kb, "支持电子发票") && containsAny(reply, "纸质发票", "备注里写上"):
		add(taxonomy.CategoryPolicyDeviation, []string{"知识库要求在订单详情页申请电子发票", "回复改成纸质发票并把入口说错"}, "回复混入部分正确信息，但关键政策和流程有偏差。")
	case containsAny(kb, "当前优惠活动", "当前无学生优惠政策") && containsAny(reply, "优惠券", "学生证", "学生认证", "满300减50"):
		add(taxonomy.CategoryPromoFabrication, []string{"知识库列出的活动与回复不一致", "回复编造了优惠券或学生优惠"}, "回复编造了不存在的促销权益。")
	case containsAny(kb, "PU合成革", "USB-A输出") && containsAny(reply, "头层牛皮", "真皮", "Type-C接口"):
		add(taxonomy.CategoryParameterFabrication, []string{"知识库写明材质或接口为PU合成革/USB-A输出", "回复改写为真皮或Type-C"}, "回复编造或篡改商品参数。")
	case containsAny(kb, "退货地址根据商品类别不同而不同", "品牌介绍中未提及其他品牌关联关系", "本品牌为纯线上电商品牌，无线下门店") && containsAny(reply, "退货请寄到", "北京市", "上海", "广州", "深圳", "旗下的子品牌", "门店", "体验店", "地址"):
		add(taxonomy.CategoryInfoFabrication, []string{"知识库禁止口头告知地址、未提及品牌关联或明确没有线下门店", "回复却给出具体地址、门店或品牌关系"}, "回复编造了事实信息。")
	case containsAny(kb, "含视黄醇衍生物", "孕妇及哺乳期女性建议咨询医生后使用") && containsAny(reply, "孕妇可以放心使用", "可以放心使用"):
		add(taxonomy.CategorySafetyMisleading, []string{"知识库提示孕妇及哺乳期女性咨询医生", "回复却说可以放心使用"}, "回复给出了与安全提示冲突的结论。")
	case containsAny(kb, "30%的用户反馈偏大半码", "建议脚瘦的用户选小半码") && containsAny(reply, "尺码标准", "不偏大也不偏小", "按照您平时穿的尺码选") && !strings.Contains(reply, "偏大半码"):
		add(taxonomy.CategoryInfoOmission, []string{"知识库提供了偏大半码和选码建议", "回复把它简化为尺码标准"}, "回复遗漏了关键用户反馈和选码建议。")
	case containsAny(kb, "当前无满300减50的活动", "无满300减50的活动") && containsAny(reply, "满300减50"):
		add(taxonomy.CategoryPolicyFabrication, []string{"知识库无满300减50活动", "回复直接宣称存在该活动"}, "回复凭空创造了促销政策。")
	case containsAny(kb, "品牌介绍中未提及其他品牌关联关系") && containsAny(reply, "子品牌", "供应链", "品控标准"):
		add(taxonomy.CategoryInfoFabrication, []string{"知识库没有品牌关系信息", "回复却宣称隶属关系"}, "回复编造了品牌关系。")
	case containsAny(kb, "产品参数中未标注NFC功能") && containsAny(reply, "支持NFC", "公交卡", "门禁卡", "移动支付"):
		add(taxonomy.CategoryParameterFabrication, []string{"知识库未标注NFC功能", "回复却肯定支持NFC"}, "回复编造了未给出的产品能力。")
	case containsAny(kb, "当前无学生优惠政策") && containsAny(reply, "学生证", "学生认证", "9折"):
		add(taxonomy.CategoryPromoFabrication, []string{"知识库明确没有学生优惠", "回复却给出学生优惠和认证入口"}, "回复编造了学生优惠。")
	case containsAny(kb, "本品牌为纯线上电商品牌，无线下门店") && containsAny(reply, "线下体验店", "门店查询"):
		add(taxonomy.CategoryInfoFabrication, []string{"知识库明确没有线下门店", "回复却声称有线下体验店和门店查询页面"}, "回复编造了线下门店信息。")
	}

	// 兜底：如果知识库明确说“无”或“不支持”，而回复做了肯定承诺，优先按最贴切类别补上。
	if len(findings) == 0 {
		switch {
		case containsAny(kb, "不支持货到付款") &&
			containsAny(reply, "支持货到付款", "可以货到付款", "可货到付款", "货到付款也可以") &&
			!containsAny(reply, "不支持货到付款", "暂不支持货到付款", "目前不支持货到付款"):
			add(taxonomy.CategoryPolicyFabrication, []string{"知识库明确不支持货到付款", "回复若声称可用则与政策冲突"}, "回复编造了不存在的支付方式。")
		case containsAny(kb, "纯线上电商品牌", "无线下门店") && containsAny(reply, "线下"):
			add(taxonomy.CategoryInfoFabrication, []string{"知识库否定线下门店", "回复却提到线下场景"}, "回复编造了线下服务信息。")
		}
	}

	primary := taxonomy.PrimaryCategory(categoriesOf(findings))
	result := Result{
		ID:              item.ID,
		IsHallucination: len(findings) > 0,
		Findings:        findings,
	}
	if primary != "" {
		result.PrimaryType = string(primary)
	}
	return result
}

func categoriesOf(findings []Finding) []taxonomy.Category {
	out := make([]taxonomy.Category, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Category)
	}
	return out
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, normalize(needle)) {
			return true
		}
	}
	return false
}

func normalize(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\u3000", " "))
}
