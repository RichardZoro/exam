package stats

import (
	"testing"
	"time"

	"github.com/RichardZoro/exam/0111/internal/data"
)

func TestAnalyzeSample(t *testing.T) {
	tickets := []data.Ticket{
		mustTicket(t, "A1", "2024-06-01 09:00", "退款", "退款太慢", "高", 72, 2, "在线", true),
		mustTicket(t, "A2", "2024-06-01 12:00", "退款", "还没退", "高", 48, 1, "电话", false),
		mustTicket(t, "A3", "2024-06-02 10:00", "物流", "物流没更新", "中", 4, 4, "在线", true),
	}
	analysis := Analyze("sample.json", tickets)
	if analysis.TotalTickets != 3 {
		t.Fatalf("total = %d", analysis.TotalTickets)
	}
	if len(analysis.UnresolvedTickets) != 1 {
		t.Fatalf("unresolved = %d", len(analysis.UnresolvedTickets))
	}
	if analysis.Overview.LowSatisfactionCount != 2 {
		t.Fatalf("low sat = %d", analysis.Overview.LowSatisfactionCount)
	}
	if len(analysis.Anomalies) == 0 {
		t.Fatal("expected anomalies")
	}
}

func TestAnalyzeEmpty(t *testing.T) {
	analysis := Analyze("empty.json", nil)
	if analysis.TotalTickets != 0 {
		t.Fatalf("total = %d", analysis.TotalTickets)
	}
	if !analysis.GeneratedAt.After(time.Time{}) {
		t.Fatal("generated_at should be set")
	}
	if len(analysis.Trend) != 0 {
		t.Fatalf("trend = %d", len(analysis.Trend))
	}
}

func mustTicket(t *testing.T, id, created, category, desc, priority string, hours, sat float64, channel string, resolved bool) data.Ticket {
	t.Helper()
	ticket, err := parseTicket(id, created, category, desc, priority, hours, sat, channel, resolved)
	if err != nil {
		t.Fatal(err)
	}
	return ticket
}

func parseTicket(id, created, category, desc, priority string, hours, sat float64, channel string, resolved bool) (data.Ticket, error) {
	return data.Ticket{
		TicketID:            id,
		CreatedAt:           mustParse(created),
		CreatedAtRaw:        created,
		Category:            category,
		Description:         desc,
		Priority:            priority,
		ResolutionTimeHours: hours,
		Satisfaction:        sat,
		Channel:             channel,
		IsResolved:          resolved,
	}, nil
}

func mustParse(created string) time.Time {
	ts, _ := time.ParseInLocation(data.TimeLayout, created, time.Local)
	return ts
}
