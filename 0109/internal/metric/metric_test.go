package metric

import "testing"

func TestScoreReplyRewardsUsefulSpecificAnswer(t *testing.T) {
	scores := ScoreReply(Input{
		ID:             "case_good",
		UserQuestion:   "刚下单还没发货能取消吗",
		AutoReply:      "您好，订单未发货前可以取消。请提供订单号，我帮您操作，取消后1-3个工作日退款到账。",
		HumanReference: "还没发货可以取消。请告诉我订单号，我帮您操作。取消后1-3个工作日退款到账。",
		AnnotatorNotes: "自动回复基本正确，给出了操作路径，也能主动帮用户处理，作为自动回复可接受。",
	})
	total := WeightedTotal(scores)
	if total < 75 {
		t.Fatalf("WeightedTotal() = %.1f, want >= 75; scores=%+v", total, scores)
	}
}

func TestScoreReplyPenalizesGenericSelfService(t *testing.T) {
	scores := ScoreReply(Input{
		ID:             "case_bad",
		UserQuestion:   "我的退款什么时候能到账",
		AutoReply:      "退款时间取决于银行处理速度，您可以在订单详情页查看退款进度，如有疑问请联系客服。",
		HumanReference: "我帮您查退款进度，请问订单号是？",
		AnnotatorNotes: "用户问的是具体退款，需要查具体订单。自动回复给了通用说明但没有帮用户查实际状态。",
	})
	total := WeightedTotal(scores)
	if total >= 70 {
		t.Fatalf("WeightedTotal() = %.1f, want < 70; scores=%+v", total, scores)
	}
}

func TestWeightedTotal(t *testing.T) {
	total := WeightedTotal([]Score{
		{Name: "a", Weight: 0.5, Score: 5},
		{Name: "b", Weight: 0.5, Score: 3},
	})
	if total != 80 {
		t.Fatalf("WeightedTotal() = %.1f, want 80.0", total)
	}
}
