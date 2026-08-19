package report

import (
	"strings"
	"testing"

	"github.com/RichardZoro/exam/0110/internal/eval"
)

func TestBuildMarkdown(t *testing.T) {
	md := BuildMarkdown(JSONReport{
		Analysis: eval.Analysis{
			Summary: eval.Summary{Total: 1, ActualPos: 1, ActualNeg: 0, Precision: 1, Recall: 1, F1: 1, Accuracy: 1},
		},
	})
	if !strings.Contains(md, "幻觉检测报告") {
		t.Fatal("missing title")
	}
}

