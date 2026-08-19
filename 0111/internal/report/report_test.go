package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RichardZoro/exam/0111/internal/anomaly"
	"github.com/RichardZoro/exam/0111/internal/stats"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	analysis := stats.Analysis{
		SourceFile:      "sample.json",
		GeneratedAt:     time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
		TotalTickets:    1,
		Overview:        stats.Overview{UnresolvedRate: 25, AvgResolutionHours: 12, LongTicketThresholdHour: 24, AvgSatisfaction: 3},
		Trend:           []stats.DailyTrend{{Date: "2024-06-01", Count: 1}},
		Categories:      []stats.GroupStat{{Name: "退款", Count: 1, Percent: 100}},
		Anomalies:       []anomaly.Signal{{Severity: "high", Dimension: "time", Title: "test", Evidence: "e", Recommendation: "r"}},
		Recommendations: []string{"建议1"},
	}
	if err := Write(dir, analysis); err != nil {
		t.Fatalf("Write: %v", err)
	}
	for _, name := range []string{"report.md", "report.json"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s missing: %v", name, err)
		}
	}
	md, err := os.ReadFile(filepath.Join(dir, "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "客服工单趋势分析报告") {
		t.Fatal("markdown title missing")
	}
}
