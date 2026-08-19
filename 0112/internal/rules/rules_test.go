package rules

import "testing"

func TestExtractBusinessRules(t *testing.T) {
	text := `普通商品：7 天无理由退货
质量问题：30 天内可退换
合作快递：中通、韵达、圆通（系统自动分配）
在线客服：9:00-22:00`

	got := Extract(text)
	if got.NoReasonReturnDays != 7 {
		t.Fatalf("NoReasonReturnDays = %d", got.NoReasonReturnDays)
	}
	if got.QualityReturnDays != 30 {
		t.Fatalf("QualityReturnDays = %d", got.QualityReturnDays)
	}
	if got.ExpectedCourierText() != "中通、韵达、圆通" {
		t.Fatalf("ExpectedCourierText = %q", got.ExpectedCourierText())
	}
}
