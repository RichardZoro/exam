package anomaly

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/RichardZoro/exam/0111/internal/data"
)

type Signal struct {
	Kind           string   `json:"kind"`
	Severity       string   `json:"severity"`
	Dimension      string   `json:"dimension"`
	Title          string   `json:"title"`
	Evidence       string   `json:"evidence"`
	Recommendation string   `json:"recommendation"`
	TicketIDs      []string `json:"ticket_ids"`
	Value          float64  `json:"value,omitempty"`
}

type OverviewInput struct {
	Total              int
	UnresolvedCount    int
	UnresolvedRate     float64
	AvgResolutionHours float64
	AvgSatisfaction    float64
	HighPriorityCount  int
	HighPriorityRate   float64
}

type DailyTrendInput struct {
	Date               string
	Count              int
	HighPriorityCount  int
	UnresolvedCount    int
	AvgResolutionHours float64
	AvgSatisfaction    float64
}

type GroupInput struct {
	Name                 string
	Count                int
	Percent              float64
	AvgResolutionHours   float64
	AvgSatisfaction      float64
	UnresolvedCount      int
	HighPriorityCount    int
	LowSatisfactionCount int
}

type TopicInput struct {
	Topic     string
	Count     int
	TicketIDs []string
	Evidence  string
}

func Detect(tickets []data.Ticket, overview OverviewInput, trend []DailyTrendInput, categories, priorities, channels []GroupInput, topics []TopicInput) []Signal {
	var signals []Signal
	if len(trend) > 0 {
		signals = append(signals, detectTrend(trend)...)
	}
	signals = append(signals, detectDominantGroups("category", categories)...)
	signals = append(signals, detectDominantGroups("priority", priorities)...)
	signals = append(signals, detectDominantGroups("channel", channels)...)
	signals = append(signals, detectSatisfaction(categories)...)
	signals = append(signals, detectLongTickets(tickets, overview)...)
	signals = append(signals, detectTopics(topics)...)
	sort.Slice(signals, func(i, j int) bool {
		if signals[i].Severity == signals[j].Severity {
			if signals[i].Dimension == signals[j].Dimension {
				return signals[i].Title < signals[j].Title
			}
			return signals[i].Dimension < signals[j].Dimension
		}
		return severityRank(signals[i].Severity) > severityRank(signals[j].Severity)
	})
	return signals
}

func detectTrend(trend []DailyTrendInput) []Signal {
	counts := make([]float64, 0, len(trend))
	var total float64
	var peak DailyTrendInput
	for i, item := range trend {
		counts = append(counts, float64(item.Count))
		total += float64(item.Count)
		if i == 0 || item.Count > peak.Count {
			peak = item
		}
	}
	avg := total / float64(len(trend))
	std := stddev(counts)
	if peak.Count >= 5 && float64(peak.Count) >= avg*1.35 {
		return []Signal{{
			Kind:           "trend_peak",
			Severity:       "high",
			Dimension:      "time",
			Title:          fmt.Sprintf("%s 工单量出现峰值", peak.Date),
			Evidence:       fmt.Sprintf("当天工单 %d 单，明显高于日均 %.1f 单，标准差 %.1f", peak.Count, avg, std),
			Recommendation: "优先检查当天是否有发布、物流波动或系统故障引发集中咨询。",
			Value:          float64(peak.Count),
		}}
	}
	return nil
}

func detectDominantGroups(dimension string, groups []GroupInput) []Signal {
	var signals []Signal
	for _, g := range groups {
		if g.Percent >= 25 {
			signals = append(signals, Signal{
				Kind:           "dominant_group",
				Severity:       "medium",
				Dimension:      dimension,
				Title:          fmt.Sprintf("%s 占比偏高", g.Name),
				Evidence:       fmt.Sprintf("占比 %.1f%%，工单 %d 单", g.Percent, g.Count),
				Recommendation: "建立专项话术和知识库模板，降低同类工单重复进入人工队列。",
				Value:          g.Percent,
			})
		}
		if g.UnresolvedCount >= 3 && g.Count >= 5 {
			signals = append(signals, Signal{
				Kind:           "unresolved_cluster",
				Severity:       "high",
				Dimension:      dimension,
				Title:          fmt.Sprintf("%s 未解决聚集", g.Name),
				Evidence:       fmt.Sprintf("未解决 %d 单，占该类 %.1f%%", g.UnresolvedCount, float64(g.UnresolvedCount)/float64(g.Count)*100),
				Recommendation: "对该类问题建立升级路径，避免多轮转派后仍未闭环。",
				Value:          float64(g.UnresolvedCount),
			})
		}
	}
	return signals
}

func detectSatisfaction(groups []GroupInput) []Signal {
	var signals []Signal
	for _, g := range groups {
		if g.Count >= 3 && g.AvgSatisfaction <= 2.2 {
			signals = append(signals, Signal{
				Kind:           "low_satisfaction",
				Severity:       "high",
				Dimension:      "satisfaction",
				Title:          fmt.Sprintf("%s 满意度偏低", g.Name),
				Evidence:       fmt.Sprintf("平均满意度 %.2f，低满意度工单 %d 单", g.AvgSatisfaction, g.LowSatisfactionCount),
				Recommendation: "复盘该类工单的响应时长、解释清晰度和补偿策略。",
				Value:          g.AvgSatisfaction,
			})
		}
	}
	return signals
}

func detectLongTickets(tickets []data.Ticket, overview OverviewInput) []Signal {
	if overview.AvgResolutionHours <= 0 {
		return nil
	}
	threshold := math.Max(overview.AvgResolutionHours*2, 24)
	var longIDs []string
	for _, t := range tickets {
		if t.ResolutionTimeHours >= threshold {
			longIDs = append(longIDs, t.TicketID)
		}
	}
	if len(longIDs) == 0 {
		return nil
	}
	sort.Strings(longIDs)
	return []Signal{{
		Kind:           "slow_resolution",
		Severity:       "high",
		Dimension:      "sla",
		Title:          "存在超长处理工单",
		Evidence:       fmt.Sprintf("共有 %d 单处理时长达到或超过 %.1f 小时", len(longIDs), threshold),
		Recommendation: "把这类工单纳入升级监控，超过阈值自动提醒主管介入。",
		TicketIDs:      longIDs,
		Value:          threshold,
	}}
}

func detectTopics(topics []TopicInput) []Signal {
	var signals []Signal
	for _, t := range topics {
		if t.Count >= 4 {
			signals = append(signals, Signal{
				Kind:           "repeat_topic",
				Severity:       "medium",
				Dimension:      "topic",
				Title:          t.Topic + " 反复出现",
				Evidence:       fmt.Sprintf("命中 %d 单，代表性工单 %s", t.Count, strings.Join(t.TicketIDs, ", ")),
				Recommendation: t.Evidence + "，建议沉淀标准回复并做知识库入口优化。",
				TicketIDs:      append([]string(nil), t.TicketIDs...),
				Value:          float64(t.Count),
			})
		}
	}
	return signals
}

func severityRank(v string) int {
	switch v {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium":
		return 2
	default:
		return 1
	}
}

func stddev(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	mean := 0.0
	for _, v := range values {
		mean += v
	}
	mean /= float64(len(values))
	variance := 0.0
	for _, v := range values {
		d := v - mean
		variance += d * d
	}
	return math.Sqrt(variance / float64(len(values)))
}
