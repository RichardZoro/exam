package evaluator

import (
	"path/filepath"
	"testing"

	"github.com/RichardZoro/exam/0109/internal/data"
)

func TestEvaluateAggregatesAndWorstCases(t *testing.T) {
	autoRows, err := data.LoadAutoReplies(filepath.Join("..", "..", "data", "task3_auto_replies.json"))
	if err != nil {
		t.Fatal(err)
	}
	refRows, err := data.LoadHumanRefs(filepath.Join("..", "..", "data", "task3_human_ref.json"))
	if err != nil {
		t.Fatal(err)
	}
	summary, err := Evaluate(autoRows, refRows)
	if err != nil {
		t.Fatal(err)
	}
	if summary.TotalCases != 20 {
		t.Fatalf("TotalCases = %d, want 20", summary.TotalCases)
	}
	if len(summary.MetricDistribution) != 5 {
		t.Fatalf("MetricDistribution len = %d, want 5", len(summary.MetricDistribution))
	}
	if len(summary.WorstCases) != 3 {
		t.Fatalf("WorstCases len = %d, want 3", len(summary.WorstCases))
	}
	for i := 1; i < len(summary.WorstCases); i++ {
		if summary.WorstCases[i-1].OverallScore > summary.WorstCases[i].OverallScore {
			t.Fatalf("WorstCases not sorted: %+v", summary.WorstCases)
		}
	}
	if summary.HumanValidation.ComparedCases == 0 {
		t.Fatal("HumanValidation.ComparedCases = 0, want > 0")
	}
}

func TestEvaluateMissingReference(t *testing.T) {
	_, err := Evaluate([]data.AutoReply{{
		ID:           "missing",
		UserQuestion: "question",
		AutoReply:    "reply",
	}}, nil)
	if err == nil {
		t.Fatal("Evaluate() error = nil, want missing reference error")
	}
}
