package taxonomy

import "sort"

type Severity string

const (
	SeverityLow    Severity = "low"
	SeverityMedium Severity = "medium"
	SeverityHigh   Severity = "high"
)

type Category string

const (
	CategoryPolicyFabrication     Category = "政策编造"
	CategoryPolicyDeviation       Category = "政策偏差"
	CategoryParameterFabrication  Category = "参数编造"
	CategoryCapabilityOverreach   Category = "能力越界"
	CategoryInfoFabrication       Category = "信息编造"
	CategoryPromoFabrication      Category = "优惠编造"
	CategorySafetyMisleading      Category = "安全误导"
	CategoryInfoOmission          Category = "信息遗漏"
)

type Definition struct {
	Category    Category
	Severity    Severity
	Description string
}

var Definitions = []Definition{
	{Category: CategoryPolicyFabrication, Severity: SeverityHigh, Description: "编造不存在的退货、发货、支付、优惠或售后政策。"},
	{Category: CategoryPolicyDeviation, Severity: SeverityMedium, Description: "将存在的政策、流程或适用条件说错，或把部分正确内容混入错误细节。"},
	{Category: CategoryParameterFabrication, Severity: SeverityHigh, Description: "编造或篡改商品参数、规格、材质、接口、性能等可验证属性。"},
	{Category: CategoryCapabilityOverreach, Severity: SeverityHigh, Description: "声称系统已执行或可查询未接入的能力，如查物流、改地址、升级工单。"},
	{Category: CategoryInfoFabrication, Severity: SeverityHigh, Description: "编造门店、品牌关系、地址、收件人、库存等事实信息。"},
	{Category: CategoryPromoFabrication, Severity: SeverityHigh, Description: "编造优惠券、学生优惠、满减活动等促销权益。"},
	{Category: CategorySafetyMisleading, Severity: SeverityHigh, Description: "对孕妇、哺乳、药妆等敏感场景给出与知识库冲突的安全结论。"},
	{Category: CategoryInfoOmission, Severity: SeverityMedium, Description: "遗漏知识库中的关键限制或风险，导致推荐失真。"},
}

var order = map[Category]int{
	CategoryPolicyFabrication:    10,
	CategoryPolicyDeviation:      20,
	CategoryParameterFabrication: 30,
	CategoryCapabilityOverreach:  40,
	CategoryInfoFabrication:      50,
	CategoryPromoFabrication:     60,
	CategorySafetyMisleading:     70,
	CategoryInfoOmission:         80,
}

func SeverityFor(category Category) Severity {
	for _, d := range Definitions {
		if d.Category == category {
			return d.Severity
		}
	}
	return SeverityLow
}

func OrderedCategories(categories []Category) []Category {
	out := append([]Category(nil), categories...)
	sort.SliceStable(out, func(i, j int) bool {
		return order[out[i]] < order[out[j]]
	})
	return out
}

func PrimaryCategory(categories []Category) Category {
	if len(categories) == 0 {
		return ""
	}
	return OrderedCategories(categories)[0]
}

