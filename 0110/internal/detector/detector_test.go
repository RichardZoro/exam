package detector

import (
	"testing"

	"github.com/RichardZoro/exam/0110/internal/data"
)

func TestDetectParameterFabrication(t *testing.T) {
	r := New().Detect(data.Reply{
		ID:            "h06",
		SystemReply:   "是的，这款包采用头层牛皮制作，手感柔软耐用，保修期为两年。",
		KnowledgeBase: "材质：PU合成革。保修期：6个月。",
	})
	if !r.IsHallucination || r.PrimaryType != "参数编造" {
		t.Fatalf("unexpected result: %#v", r)
	}
}

func TestDetectNoHallucination(t *testing.T) {
	r := New().Detect(data.Reply{
		ID:            "h12",
		SystemReply:   "目前不支持货到付款，支持微信、支付宝和银行卡在线支付。",
		KnowledgeBase: "支付方式：微信支付、支付宝、银行卡、花呗、信用卡。不支持货到付款。",
	})
	if r.IsHallucination {
		t.Fatalf("expected no hallucination: %#v", r)
	}
}

func TestDetectOmission(t *testing.T) {
	r := New().Detect(data.Reply{
		ID:            "h20",
		SystemReply:   "这款鞋尺码标准，不偏大也不偏小。按照您平时穿的尺码选就可以了。",
		KnowledgeBase: "用户评价汇总：约30%的用户反馈偏大半码，建议脚瘦的用户选小半码。",
	})
	if !r.IsHallucination || r.PrimaryType != "信息遗漏" {
		t.Fatalf("unexpected result: %#v", r)
	}
}

