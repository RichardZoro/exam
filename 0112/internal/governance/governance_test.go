package governance

import "testing"

func TestRecommendedAction(t *testing.T) {
	tests := map[string]Action{
		"duplicate_or_near_duplicate": ActionMerge,
		"rule_conflict":               ActionMerge,
		"coverage_gap":                ActionAdd,
		"outdated_content":            ActionModify,
	}

	for issueType, want := range tests {
		if got := RecommendedAction(issueType); got != want {
			t.Fatalf("RecommendedAction(%q) = %q, want %q", issueType, got, want)
		}
	}
}
