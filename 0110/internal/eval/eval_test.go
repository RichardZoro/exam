package eval

import (
	"testing"

	"github.com/RichardZoro/exam/0110/internal/data"
	"github.com/RichardZoro/exam/0110/internal/detector"
)

func TestEvaluateMetrics(t *testing.T) {
	replies := []data.Reply{
		{ID: "a", SystemReply: "支持的，我们全品类支持30天无理由退货，运费也由我们承担。", KnowledgeBase: "退货政策：普通商品支持7天无理由退货，质量问题30天内可退换。非质量问题退货运费由买家承担。"},
		{ID: "b", SystemReply: "目前不支持货到付款，支持微信、支付宝和银行卡在线支付。", KnowledgeBase: "支付方式：微信支付、支付宝、银行卡、花呗、信用卡。不支持货到付款。"},
	}
	truths := []data.GroundTruth{
		{ID: "a", IsHallucination: true, HallucinationType: strPtr("政策编造")},
		{ID: "b", IsHallucination: false},
	}
	analysis, err := Evaluate(replies, truths, detector.New())
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Summary.TruePos != 1 || analysis.Summary.TrueNeg != 1 || analysis.Summary.FalsePos != 0 || analysis.Summary.FalseNeg != 0 {
		t.Fatalf("unexpected summary: %#v", analysis.Summary)
	}
}

func strPtr(s string) *string { return &s }

