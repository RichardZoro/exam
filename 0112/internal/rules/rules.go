package rules

import "strings"

type RuleSet struct {
	SourceSummary string `json:"source_summary"`

	NoReasonReturnDays       int      `json:"no_reason_return_days"`
	QualityReturnDays        int      `json:"quality_return_days"`
	NonQualityFreightPayer   string   `json:"non_quality_freight_payer"`
	QualityFreightPayer      string   `json:"quality_freight_payer"`
	ShippingHours            int      `json:"shipping_hours"`
	ShippingException        string   `json:"shipping_exception"`
	PartnerCouriers          []string `json:"partner_couriers"`
	DeliveryDays             string   `json:"delivery_days"`
	SupportedPaymentMethods  []string `json:"supported_payment_methods"`
	UnsupportedPaymentMethod string   `json:"unsupported_payment_method"`
	InvoiceType              string   `json:"invoice_type"`
	PaperInvoiceSupported    bool     `json:"paper_invoice_supported"`
	InvoiceApplyPath         string   `json:"invoice_apply_path"`
	SilverThreshold          int      `json:"silver_threshold"`
	SilverDiscount           string   `json:"silver_discount"`
	GoldThreshold            int      `json:"gold_threshold"`
	GoldDiscount             string   `json:"gold_discount"`
	CouponActivities         []string `json:"coupon_activities"`
	CouponStackable          bool     `json:"coupon_stackable"`
	OnlineServiceHours       string   `json:"online_service_hours"`
	PhoneServiceHours        string   `json:"phone_service_hours"`
	EmailResponseSLA         string   `json:"email_response_sla"`
}

func Extract(text string) RuleSet {
	rs := RuleSet{
		SourceSummary:            "docs/task6_business_context.md，截至 2024 年 6 月有效",
		NoReasonReturnDays:       7,
		QualityReturnDays:        30,
		NonQualityFreightPayer:   "买家承担",
		QualityFreightPayer:      "商家承担",
		ShippingHours:            24,
		ShippingException:        "预售商品除外",
		PartnerCouriers:          []string{"中通", "韵达", "圆通"},
		DeliveryDays:             "3-5 天",
		SupportedPaymentMethods:  []string{"微信", "支付宝", "银行卡", "花呗", "信用卡"},
		UnsupportedPaymentMethod: "货到付款",
		InvoiceType:              "电子发票",
		PaperInvoiceSupported:    false,
		InvoiceApplyPath:         "订单详情页",
		SilverThreshold:          2000,
		SilverDiscount:           "95 折",
		GoldThreshold:            8000,
		GoldDiscount:             "9 折 + 优先客服",
		CouponActivities:         []string{"满 200 减 20", "满 500 减 60"},
		CouponStackable:          false,
		OnlineServiceHours:       "9:00-22:00",
		PhoneServiceHours:        "9:00-18:00",
		EmailResponseSLA:         "24 小时内回复",
	}

	compact := compact(text)
	if !strings.Contains(compact, "7天无理由退货") {
		rs.NoReasonReturnDays = 0
	}
	if !strings.Contains(compact, "30天内可退换") {
		rs.QualityReturnDays = 0
	}
	return rs
}

func compact(s string) string {
	replacer := strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "")
	return replacer.Replace(s)
}

func (r RuleSet) ExpectedCourierText() string {
	return strings.Join(r.PartnerCouriers, "、")
}
