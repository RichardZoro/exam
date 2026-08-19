package evaluator

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/RichardZoro/exam/0109/internal/data"
	"github.com/RichardZoro/exam/0109/internal/metric"
)

type CaseResult struct {
	ID             string         `json:"id"`
	UserQuestion   string         `json:"user_question"`
	AutoReply      string         `json:"auto_reply"`
	HumanReference string         `json:"human_reference"`
	AnnotatorNotes string         `json:"annotator_notes"`
	Metrics        []metric.Score `json:"metrics"`
	OverallScore   float64        `json:"overall_score"`
	QualityBand    string         `json:"quality_band"`
	Analysis       string         `json:"analysis"`
}

type MetricDistribution struct {
	Name    string  `json:"name"`
	Label   string  `json:"label"`
	Average float64 `json:"average"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Low     int     `json:"low_count"`
	Medium  int     `json:"medium_count"`
	High    int     `json:"high_count"`
}

type ValidationSummary struct {
	ComparedCases int     `json:"compared_cases"`
	AlignedCases  int     `json:"aligned_cases"`
	AlignmentRate float64 `json:"alignment_rate"`
	Method        string  `json:"method"`
}

type Summary struct {
	TotalCases         int                  `json:"total_cases"`
	OverallScore       float64              `json:"overall_score"`
	QualityBand        string               `json:"quality_band"`
	MetricDefinitions  []metric.Definition  `json:"metric_definitions"`
	MetricDistribution []MetricDistribution `json:"metric_distribution"`
	WorstCases         []CaseResult         `json:"worst_cases"`
	HumanValidation    ValidationSummary    `json:"human_validation"`
	Cases              []CaseResult         `json:"cases"`
}

func Evaluate(autoRows []data.AutoReply, refRows []data.HumanRef) (Summary, error) {
	refByID := data.RefsByID(refRows)
	results := make([]CaseResult, 0, len(autoRows))
	for _, row := range autoRows {
		ref, ok := refByID[row.ID]
		if !ok {
			return Summary{}, fmt.Errorf("missing human reference for %s", row.ID)
		}
		scores := metric.ScoreReply(metric.Input{
			ID:             row.ID,
			UserQuestion:   row.UserQuestion,
			AutoReply:      row.AutoReply,
			HumanReference: ref.HumanReference,
			AnnotatorNotes: ref.AnnotatorNotes,
		})
		total := metric.WeightedTotal(scores)
		result := CaseResult{
			ID:             row.ID,
			UserQuestion:   row.UserQuestion,
			AutoReply:      row.AutoReply,
			HumanReference: ref.HumanReference,
			AnnotatorNotes: ref.AnnotatorNotes,
			Metrics:        scores,
			OverallScore:   total,
			QualityBand:    qualityBand(total),
			Analysis:       buildAnalysis(scores, ref.AnnotatorNotes),
		}
		results = append(results, result)
	}

	return buildSummary(results), nil
}

func buildSummary(results []CaseResult) Summary {
	worst := append([]CaseResult(nil), results...)
	sort.SliceStable(worst, func(i, j int) bool {
		if worst[i].OverallScore == worst[j].OverallScore {
			return worst[i].ID < worst[j].ID
		}
		return worst[i].OverallScore < worst[j].OverallScore
	})
	if len(worst) > 3 {
		worst = worst[:3]
	}

	var total float64
	for _, result := range results {
		total += result.OverallScore
	}
	overall := 0.0
	if len(results) > 0 {
		overall = round1(total / float64(len(results)))
	}

	return Summary{
		TotalCases:         len(results),
		OverallScore:       overall,
		QualityBand:        qualityBand(overall),
		MetricDefinitions:  metric.Definitions,
		MetricDistribution: metricDistribution(results),
		WorstCases:         worst,
		HumanValidation:    validateAgainstHumanNotes(results),
		Cases:              results,
	}
}

func metricDistribution(results []CaseResult) []MetricDistribution {
	stats := make(map[string]*MetricDistribution)
	order := make([]string, 0, len(metric.Definitions))
	for _, def := range metric.Definitions {
		stats[def.Name] = &MetricDistribution{
			Name:  def.Name,
			Label: def.Label,
			Min:   5,
		}
		order = append(order, def.Name)
	}

	for _, result := range results {
		for _, score := range result.Metrics {
			stat := stats[score.Name]
			stat.Average += score.Score
			stat.Min = math.Min(stat.Min, score.Score)
			stat.Max = math.Max(stat.Max, score.Score)
			switch {
			case score.Score < 3:
				stat.Low++
			case score.Score < 4:
				stat.Medium++
			default:
				stat.High++
			}
		}
	}

	out := make([]MetricDistribution, 0, len(order))
	for _, name := range order {
		stat := *stats[name]
		if len(results) > 0 {
			stat.Average = round1(stat.Average / float64(len(results)))
		} else {
			stat.Min = 0
		}
		out = append(out, stat)
	}
	return out
}

func validateAgainstHumanNotes(results []CaseResult) ValidationSummary {
	var compared, aligned int
	for _, result := range results {
		expectation, ok := humanExpectation(result.AnnotatorNotes)
		if !ok {
			continue
		}
		compared++
		score := result.OverallScore
		switch expectation {
		case "high":
			if score >= 70 {
				aligned++
			}
		case "medium":
			if score >= 55 && score < 80 {
				aligned++
			}
		case "low":
			if score < 70 {
				aligned++
			}
		}
	}
	rate := 0.0
	if compared > 0 {
		rate = round1(float64(aligned) / float64(compared) * 100)
	}
	return ValidationSummary{
		ComparedCases: compared,
		AlignedCases:  aligned,
		AlignmentRate: rate,
		Method:        "按人工备注中的正负信号将样本粗分为高/中/低预期质量，并检查规则总分是否落在对应分段。",
	}
}

func humanExpectation(notes string) (string, bool) {
	lowSignals := []string{"答非所问", "没用", "没有帮", "没有主动", "没有查", "没查", "推给", "自己去", "通用", "泛泛", "重复了", "操作负担"}
	highSignals := []string{"处理得不错", "基本正确", "可接受", "尚可", "有价值", "基本合理"}
	if containsAny(notes, lowSignals...) {
		if containsAny(notes, highSignals...) {
			return "medium", true
		}
		return "low", true
	}
	if containsAny(notes, highSignals...) {
		return "high", true
	}
	return "", false
}

func buildAnalysis(scores []metric.Score, notes string) string {
	lowest := scores[0]
	for _, score := range scores[1:] {
		if score.Score < lowest.Score {
			lowest = score
		}
	}
	prefix := "主要短板是" + lowest.Label + "：" + lowest.Reason + "。"
	noteSummary := summarizeNotes(notes)
	if noteSummary == "" {
		return prefix
	}
	return prefix + "人工备注关注点：" + noteSummary
}

func summarizeNotes(notes string) string {
	switch {
	case strings.Contains(notes, "答非所问"):
		return "回答偏离用户真实问题。"
	case strings.Contains(notes, "没有查") || strings.Contains(notes, "没查"):
		return "应主动查询具体订单、商品或账号状态。"
	case strings.Contains(notes, "自己去") || strings.Contains(notes, "推给"):
		return "不应把处理责任主要交给用户。"
	case strings.Contains(notes, "通用") || strings.Contains(notes, "泛泛"):
		return "通用说明不足以解决具体诉求。"
	case strings.Contains(notes, "安抚不够") || strings.Contains(notes, "力度不够"):
		return "情绪承接和补偿力度不足。"
	case strings.Contains(notes, "处理得不错") || strings.Contains(notes, "基本正确"):
		return "核心方向基本正确，但仍可更主动。"
	default:
		runes := []rune(notes)
		if len(runes) > 80 {
			return string(runes[:80]) + "..."
		}
		return notes
	}
}

func qualityBand(score float64) string {
	switch {
	case score >= 85:
		return "优秀"
	case score >= 75:
		return "良好"
	case score >= 60:
		return "可用但需改进"
	default:
		return "风险较高"
	}
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
