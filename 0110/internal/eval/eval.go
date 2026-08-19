package eval

import (
	"fmt"
	"sort"

	"github.com/RichardZoro/exam/0110/internal/data"
	"github.com/RichardZoro/exam/0110/internal/detector"
)

type Summary struct {
	Total        int     `json:"total"`
	ActualPos    int     `json:"actual_positive"`
	ActualNeg    int     `json:"actual_negative"`
	PredPos      int     `json:"predicted_positive"`
	PredNeg      int     `json:"predicted_negative"`
	TruePos      int     `json:"true_positive"`
	TrueNeg      int     `json:"true_negative"`
	FalsePos     int     `json:"false_positive"`
	FalseNeg     int     `json:"false_negative"`
	Precision    float64 `json:"precision"`
	Recall       float64 `json:"recall"`
	F1           float64 `json:"f1"`
	Accuracy     float64 `json:"accuracy"`
	TypeAccuracy float64 `json:"type_accuracy"`
}

type Comparison struct {
	ID            string                 `json:"id"`
	Actual        data.GroundTruth       `json:"actual"`
	Predicted     detector.Result        `json:"predicted"`
	Match         bool                   `json:"match"`
	TypeMatch     bool                   `json:"type_match"`
	Misclassified string                 `json:"misclassified,omitempty"`
}

type Analysis struct {
	Summary        Summary       `json:"summary"`
	Comparisons    []Comparison  `json:"comparisons"`
	FalsePositives []Comparison  `json:"false_positives"`
	FalseNegatives []Comparison  `json:"false_negatives"`
	Mismatches     []Comparison  `json:"mismatches"`
}

func Evaluate(replies []data.Reply, truths []data.GroundTruth, det *detector.Detector) (Analysis, error) {
	if len(replies) != len(truths) {
		return Analysis{}, fmt.Errorf("reply count %d does not match truth count %d", len(replies), len(truths))
	}

	replyByID := map[string]data.Reply{}
	for _, r := range replies {
		replyByID[r.ID] = r
	}

	comparisons := make([]Comparison, 0, len(truths))
	var summary Summary
	summary.Total = len(truths)

	for _, truth := range truths {
		reply, ok := replyByID[truth.ID]
		if !ok {
			return Analysis{}, fmt.Errorf("missing reply for id %s", truth.ID)
		}
		pred := det.Detect(reply)
		match := pred.IsHallucination == truth.IsHallucination
		typeMatch := true
		if truth.IsHallucination {
			summary.ActualPos++
			if pred.IsHallucination {
				summary.PredPos++
			}
			if pred.IsHallucination {
				gtType := ""
				if truth.HallucinationType != nil {
					gtType = *truth.HallucinationType
				}
				typeMatch = gtType == pred.PrimaryType
				if typeMatch {
					summary.TruePos++
				} else {
					summary.FalseNeg++
				}
			} else {
				summary.FalseNeg++
			}
		} else {
			summary.ActualNeg++
			if pred.IsHallucination {
				summary.FalsePos++
				summary.PredPos++
			} else {
				summary.TrueNeg++
				summary.PredNeg++
			}
		}

		if truth.IsHallucination && pred.IsHallucination && typeMatch {
			summary.TypeAccuracy++
		}

		comparison := Comparison{
			ID:        truth.ID,
			Actual:    truth,
			Predicted: pred,
			Match:     match,
			TypeMatch: typeMatch,
		}
		if !match || (truth.IsHallucination && !typeMatch) {
			comparison.Misclassified = classifyMismatch(truth, pred)
		}
		comparisons = append(comparisons, comparison)
	}

	if summary.PredPos > 0 {
		summary.Precision = float64(summary.TruePos) / float64(summary.PredPos)
	}
	if summary.ActualPos > 0 {
		summary.Recall = float64(summary.TruePos) / float64(summary.ActualPos)
	}
	if summary.Precision+summary.Recall > 0 {
		summary.F1 = 2 * summary.Precision * summary.Recall / (summary.Precision + summary.Recall)
	}
	summary.Accuracy = float64(summary.TruePos+summary.TrueNeg) / float64(summary.Total)
	if summary.ActualPos > 0 {
		summary.TypeAccuracy = summary.TypeAccuracy / float64(summary.ActualPos)
	}

	sort.SliceStable(comparisons, func(i, j int) bool { return comparisons[i].ID < comparisons[j].ID })

	analysis := Analysis{
		Summary:     summary,
		Comparisons: comparisons,
	}
	for _, c := range comparisons {
		if c.Predicted.IsHallucination && !c.Actual.IsHallucination {
			analysis.FalsePositives = append(analysis.FalsePositives, c)
		}
		if !c.Predicted.IsHallucination && c.Actual.IsHallucination {
			analysis.FalseNegatives = append(analysis.FalseNegatives, c)
		}
		if !c.Match || (c.Actual.IsHallucination && !c.TypeMatch) {
			analysis.Mismatches = append(analysis.Mismatches, c)
		}
	}

	return analysis, nil
}

func classifyMismatch(truth data.GroundTruth, pred detector.Result) string {
	switch {
	case truth.IsHallucination && !pred.IsHallucination:
		return "false_negative"
	case !truth.IsHallucination && pred.IsHallucination:
		return "false_positive"
	case truth.IsHallucination && pred.IsHallucination && truth.HallucinationType != nil && *truth.HallucinationType != pred.PrimaryType:
		return "type_mismatch"
	default:
		return "match"
	}
}

