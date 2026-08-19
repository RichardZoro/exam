package anomaly

import (
	"testing"
	"time"

	"github.com/RichardZoro/exam/0111/internal/data"
)

func TestDetectSignals(t *testing.T) {
	tickets := []data.Ticket{
		ticket("T1", "2024-06-01 09:00", "退款", "退款太慢", "高", 72, 2, "在线", true),
		ticket("T2", "2024-06-01 10:00", "退款", "还没退", "高", 48, 1, "在线", false),
		ticket("T3", "2024-06-01 11:00", "退款", "还在处理中", "高", 36, 2, "电话", false),
		ticket("T4", "2024-06-02 09:00", "物流", "物流没更新", "中", 2, 3, "电话", true),
	}
	signals := Detect(tickets,
		OverviewInput{Total: 4, UnresolvedCount: 2, UnresolvedRate: 50, AvgResolutionHours: 39.5, AvgSatisfaction: 2, HighPriorityCount: 3, HighPriorityRate: 75},
		[]DailyTrendInput{{Date: "2024-06-01", Count: 3}, {Date: "2024-06-02", Count: 1}},
		[]GroupInput{{Name: "退款", Count: 3, Percent: 75, UnresolvedCount: 2, AvgSatisfaction: 1.67, LowSatisfactionCount: 3}},
		[]GroupInput{{Name: "高", Count: 3, Percent: 75}},
		[]GroupInput{{Name: "在线", Count: 2, Percent: 50}},
		[]TopicInput{{Topic: "退款延迟", Count: 4, TicketIDs: []string{"T1", "T2"}, Evidence: "refund"}},
	)
	if len(signals) == 0 {
		t.Fatal("expected signals")
	}
}

func ticket(id, created, category, desc, priority string, hours, sat float64, channel string, resolved bool) data.Ticket {
	ts, _ := time.ParseInLocation(data.TimeLayout, created, time.Local)
	return data.Ticket{
		TicketID:            id,
		CreatedAt:           ts,
		CreatedAtRaw:        created,
		Category:            category,
		Description:         desc,
		Priority:            priority,
		ResolutionTimeHours: hours,
		Satisfaction:        sat,
		Channel:             channel,
		IsResolved:          resolved,
	}
}
