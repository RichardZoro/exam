package stats

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/RichardZoro/exam/0111/internal/anomaly"
	"github.com/RichardZoro/exam/0111/internal/data"
)

type Analysis struct {
	SourceFile             string           `json:"source_file"`
	GeneratedAt            time.Time        `json:"generated_at"`
	TotalTickets           int              `json:"total_tickets"`
	DateRange              DateRange        `json:"date_range"`
	Overview               Overview         `json:"overview"`
	Trend                  []DailyTrend     `json:"trend"`
	Categories             []GroupStat      `json:"categories"`
	Priorities             []GroupStat      `json:"priorities"`
	Channels               []GroupStat      `json:"channels"`
	LongestTickets         []TicketBrief    `json:"longest_tickets"`
	LowSatisfactionTickets []TicketBrief    `json:"low_satisfaction_tickets"`
	UnresolvedTickets      []TicketBrief    `json:"unresolved_tickets"`
	RepeatTopics           []TopicStat      `json:"repeat_topics"`
	Anomalies              []anomaly.Signal `json:"anomalies"`
	Recommendations        []string         `json:"recommendations"`
}

type DateRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type Overview struct {
	ResolvedCount           int     `json:"resolved_count"`
	UnresolvedCount         int     `json:"unresolved_count"`
	UnresolvedRate          float64 `json:"unresolved_rate"`
	AvgResolutionHours      float64 `json:"avg_resolution_hours"`
	MedianResolutionHours   float64 `json:"median_resolution_hours"`
	AvgSatisfaction         float64 `json:"avg_satisfaction"`
	LowSatisfactionCount    int     `json:"low_satisfaction_count"`
	HighPriorityCount       int     `json:"high_priority_count"`
	HighPriorityRate        float64 `json:"high_priority_rate"`
	LongTicketThresholdHour float64 `json:"long_ticket_threshold_hours"`
	LongTicketCount         int     `json:"long_ticket_count"`
}

type DailyTrend struct {
	Date               string  `json:"date"`
	Count              int     `json:"count"`
	HighPriorityCount  int     `json:"high_priority_count"`
	UnresolvedCount    int     `json:"unresolved_count"`
	AvgResolutionHours float64 `json:"avg_resolution_hours"`
	AvgSatisfaction    float64 `json:"avg_satisfaction"`
}

type GroupStat struct {
	Name                 string  `json:"name"`
	Count                int     `json:"count"`
	Percent              float64 `json:"percent"`
	AvgResolutionHours   float64 `json:"avg_resolution_hours"`
	AvgSatisfaction      float64 `json:"avg_satisfaction"`
	UnresolvedCount      int     `json:"unresolved_count"`
	HighPriorityCount    int     `json:"high_priority_count"`
	LowSatisfactionCount int     `json:"low_satisfaction_count"`
}

type TicketBrief struct {
	TicketID            string  `json:"ticket_id"`
	CreatedAt           string  `json:"created_at"`
	Category            string  `json:"category"`
	Priority            string  `json:"priority"`
	Channel             string  `json:"channel"`
	ResolutionTimeHours float64 `json:"resolution_time_hours"`
	Satisfaction        float64 `json:"satisfaction"`
	IsResolved          bool    `json:"is_resolved"`
	Summary             string  `json:"summary"`
}

type TopicStat struct {
	Topic     string   `json:"topic"`
	Count     int      `json:"count"`
	TicketIDs []string `json:"ticket_ids"`
	Evidence  string   `json:"evidence"`
}

func Analyze(source string, tickets []data.Ticket) Analysis {
	ordered := append([]data.Ticket(nil), tickets...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
	})

	analysis := Analysis{
		SourceFile:   source,
		GeneratedAt:  time.Now().UTC(),
		TotalTickets: len(ordered),
		Trend:        buildTrend(ordered),
		Categories:   buildGroups(ordered, groupCategory),
		Priorities:   buildGroups(ordered, groupPriority),
		Channels:     buildGroups(ordered, groupChannel),
		RepeatTopics: buildTopics(ordered),
	}
	analysis.DateRange = buildDateRange(ordered)
	analysis.Overview = buildOverview(ordered, analysis.Trend)
	analysis.LongestTickets = selectLongest(ordered, analysis.Overview.LongTicketThresholdHour)
	analysis.LowSatisfactionTickets = selectLowSatisfaction(ordered)
	analysis.UnresolvedTickets = selectUnresolved(ordered)
	analysis.Anomalies = anomaly.Detect(
		ordered,
		anomaly.OverviewInput{
			Total:              len(ordered),
			UnresolvedCount:    analysis.Overview.UnresolvedCount,
			UnresolvedRate:     analysis.Overview.UnresolvedRate,
			AvgResolutionHours: analysis.Overview.AvgResolutionHours,
			AvgSatisfaction:    analysis.Overview.AvgSatisfaction,
			HighPriorityCount:  analysis.Overview.HighPriorityCount,
			HighPriorityRate:   analysis.Overview.HighPriorityRate,
		},
		toAnomalyTrend(analysis.Trend),
		toAnomalyGroups(analysis.Categories),
		toAnomalyGroups(analysis.Priorities),
		toAnomalyGroups(analysis.Channels),
		toAnomalyTopics(analysis.RepeatTopics),
	)
	analysis.Recommendations = buildRecommendations(analysis)
	return analysis
}

func buildDateRange(tickets []data.Ticket) DateRange {
	if len(tickets) == 0 {
		return DateRange{}
	}
	return DateRange{
		Start: tickets[0].CreatedAt.Format(data.TimeLayout),
		End:   tickets[len(tickets)-1].CreatedAt.Format(data.TimeLayout),
	}
}

func buildOverview(tickets []data.Ticket, trend []DailyTrend) Overview {
	if len(tickets) == 0 {
		return Overview{}
	}
	resolutionSum := 0.0
	satisfactionSum := 0.0
	resolved := 0
	unresolved := 0
	lowSat := 0
	highPriority := 0
	values := make([]float64, 0, len(tickets))
	for _, t := range tickets {
		resolutionSum += t.ResolutionTimeHours
		satisfactionSum += t.Satisfaction
		values = append(values, t.ResolutionTimeHours)
		if t.IsResolved {
			resolved++
		} else {
			unresolved++
		}
		if t.Satisfaction <= 2 {
			lowSat++
		}
		if isHighPriority(t.Priority) {
			highPriority++
		}
	}
	threshold := longThreshold(values)
	return Overview{
		ResolvedCount:           resolved,
		UnresolvedCount:         unresolved,
		UnresolvedRate:          round2(float64(unresolved) / float64(len(tickets)) * 100),
		AvgResolutionHours:      round2(resolutionSum / float64(len(tickets))),
		MedianResolutionHours:   round2(median(values)),
		AvgSatisfaction:         round2(satisfactionSum / float64(len(tickets))),
		LowSatisfactionCount:    lowSat,
		HighPriorityCount:       highPriority,
		HighPriorityRate:        round2(float64(highPriority) / float64(len(tickets)) * 100),
		LongTicketThresholdHour: threshold,
		LongTicketCount:         countLongTickets(tickets, threshold),
	}
}

func buildTrend(tickets []data.Ticket) []DailyTrend {
	type bucket struct {
		count             int
		resolutionSum     float64
		satisfactionSum   float64
		highPriorityCount int
		unresolvedCount   int
	}
	daily := map[string]*bucket{}
	for _, t := range tickets {
		key := t.CreatedAt.Format("2006-01-02")
		if daily[key] == nil {
			daily[key] = &bucket{}
		}
		b := daily[key]
		b.count++
		b.resolutionSum += t.ResolutionTimeHours
		b.satisfactionSum += t.Satisfaction
		if isHighPriority(t.Priority) {
			b.highPriorityCount++
		}
		if !t.IsResolved {
			b.unresolvedCount++
		}
	}
	dates := make([]string, 0, len(daily))
	for k := range daily {
		dates = append(dates, k)
	}
	sort.Strings(dates)
	trend := make([]DailyTrend, 0, len(dates))
	for _, date := range dates {
		b := daily[date]
		trend = append(trend, DailyTrend{
			Date:               date,
			Count:              b.count,
			HighPriorityCount:  b.highPriorityCount,
			UnresolvedCount:    b.unresolvedCount,
			AvgResolutionHours: round2(b.resolutionSum / float64(b.count)),
			AvgSatisfaction:    round2(b.satisfactionSum / float64(b.count)),
		})
	}
	return trend
}

func buildGroups(tickets []data.Ticket, selector func(data.Ticket) string) []GroupStat {
	if len(tickets) == 0 {
		return nil
	}
	type bucket struct {
		count                int
		resolutionSum        float64
		satisfactionSum      float64
		unresolvedCount      int
		highPriorityCount    int
		lowSatisfactionCount int
	}
	grouped := map[string]*bucket{}
	for _, t := range tickets {
		key := selector(t)
		if grouped[key] == nil {
			grouped[key] = &bucket{}
		}
		b := grouped[key]
		b.count++
		b.resolutionSum += t.ResolutionTimeHours
		b.satisfactionSum += t.Satisfaction
		if !t.IsResolved {
			b.unresolvedCount++
		}
		if isHighPriority(t.Priority) {
			b.highPriorityCount++
		}
		if t.Satisfaction <= 2 {
			b.lowSatisfactionCount++
		}
	}
	names := make([]string, 0, len(grouped))
	for k := range grouped {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		if grouped[names[i]].count == grouped[names[j]].count {
			return names[i] < names[j]
		}
		return grouped[names[i]].count > grouped[names[j]].count
	})
	stats := make([]GroupStat, 0, len(names))
	total := float64(len(tickets))
	for _, name := range names {
		b := grouped[name]
		stats = append(stats, GroupStat{
			Name:                 name,
			Count:                b.count,
			Percent:              round2(float64(b.count) / total * 100),
			AvgResolutionHours:   round2(b.resolutionSum / float64(b.count)),
			AvgSatisfaction:      round2(b.satisfactionSum / float64(b.count)),
			UnresolvedCount:      b.unresolvedCount,
			HighPriorityCount:    b.highPriorityCount,
			LowSatisfactionCount: b.lowSatisfactionCount,
		})
	}
	return stats
}

func buildTopics(tickets []data.Ticket) []TopicStat {
	rules := []struct {
		topic    string
		keywords []string
		evidence string
	}{
		{"退款延迟", []string{"退款", "还在处理", "没退", "未退"}, "退款申请仍在处理中或长期未完成"},
		{"重复扣款", []string{"重复扣款", "扣了两次", "扣了两笔", "多扣"}, "用户反馈同一笔订单出现重复扣款"},
		{"物流停滞", []string{"物流", "没有更新", "未更新", "异常", "没发货"}, "物流信息长时间无更新或异常"},
		{"客服机器人重复回复", []string{"机器人", "重复", "同样的话"}, "机器人回复重复且未解决问题"},
		{"运费争议", []string{"运费", "垫付", "报销"}, "退款或退货过程中的运费争议"},
	}
	counts := map[string]*TopicStat{}
	for _, t := range tickets {
		text := t.Category + " " + t.Description
		for _, rule := range rules {
			if containsAny(text, rule.keywords) {
				if counts[rule.topic] == nil {
					counts[rule.topic] = &TopicStat{Topic: rule.topic, Evidence: rule.evidence}
				}
				stat := counts[rule.topic]
				stat.Count++
				stat.TicketIDs = append(stat.TicketIDs, t.TicketID)
				break
			}
		}
	}
	topics := make([]TopicStat, 0, len(counts))
	for _, stat := range counts {
		if stat.Count >= 2 {
			topics = append(topics, *stat)
		}
	}
	sort.Slice(topics, func(i, j int) bool {
		if topics[i].Count == topics[j].Count {
			return topics[i].Topic < topics[j].Topic
		}
		return topics[i].Count > topics[j].Count
	})
	return topics
}

func selectLongest(tickets []data.Ticket, threshold float64) []TicketBrief {
	selected := make([]TicketBrief, 0)
	for _, t := range tickets {
		if t.ResolutionTimeHours >= threshold && threshold > 0 {
			selected = append(selected, briefTicket(t, "处理耗时偏高"))
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		if selected[i].ResolutionTimeHours == selected[j].ResolutionTimeHours {
			return selected[i].TicketID < selected[j].TicketID
		}
		return selected[i].ResolutionTimeHours > selected[j].ResolutionTimeHours
	})
	if len(selected) > 8 {
		selected = selected[:8]
	}
	return selected
}

func selectLowSatisfaction(tickets []data.Ticket) []TicketBrief {
	selected := make([]TicketBrief, 0)
	for _, t := range tickets {
		if t.Satisfaction <= 2 {
			selected = append(selected, briefTicket(t, "满意度偏低"))
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		if selected[i].Satisfaction == selected[j].Satisfaction {
			return selected[i].TicketID < selected[j].TicketID
		}
		return selected[i].Satisfaction < selected[j].Satisfaction
	})
	if len(selected) > 8 {
		selected = selected[:8]
	}
	return selected
}

func selectUnresolved(tickets []data.Ticket) []TicketBrief {
	selected := make([]TicketBrief, 0)
	for _, t := range tickets {
		if !t.IsResolved {
			selected = append(selected, briefTicket(t, "未解决"))
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		if selected[i].CreatedAt == selected[j].CreatedAt {
			return selected[i].TicketID < selected[j].TicketID
		}
		return selected[i].CreatedAt < selected[j].CreatedAt
	})
	return selected
}

func briefTicket(t data.Ticket, summary string) TicketBrief {
	return TicketBrief{
		TicketID:            t.TicketID,
		CreatedAt:           t.CreatedAt.Format(data.TimeLayout),
		Category:            t.Category,
		Priority:            t.Priority,
		Channel:             t.Channel,
		ResolutionTimeHours: round2(t.ResolutionTimeHours),
		Satisfaction:        round2(t.Satisfaction),
		IsResolved:          t.IsResolved,
		Summary:             summary,
	}
}

func buildRecommendations(a Analysis) []string {
	var items []string
	for _, g := range a.Categories {
		if g.UnresolvedCount >= 3 || g.Percent >= 25 {
			items = append(items, "优先治理"+g.Name+"类工单，原因是占比高或未解决聚集。")
			break
		}
	}
	if a.Overview.LongTicketCount > 0 {
		items = append(items, "对长耗时工单建立升级规则，避免超过阈值后仍停留在一线排队。")
	}
	if a.Overview.LowSatisfactionCount > 0 {
		items = append(items, "针对低满意度工单复盘话术、处理时效和补偿策略。")
	}
	if len(a.UnresolvedTickets) > 0 {
		items = append(items, "对未解决工单逐单回访，先解决高优先级和跨渠道重复投诉。")
	}
	if len(a.RepeatTopics) > 0 {
		items = append(items, "对重复出现的主题建立知识库模板和标准回复，减少同类问题反复提交。")
	}
	if len(items) == 0 {
		items = append(items, "当前样本未发现明显风险，继续保持日常监控。")
	}
	return items
}

func countLongTickets(tickets []data.Ticket, threshold float64) int {
	if threshold <= 0 {
		return 0
	}
	count := 0
	for _, t := range tickets {
		if t.ResolutionTimeHours >= threshold {
			count++
		}
	}
	return count
}

func longThreshold(values []float64) float64 {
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
	std := math.Sqrt(variance / float64(len(values)))
	return round2(math.Max(mean+std, 24))
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	ordered := append([]float64(nil), values...)
	sort.Float64s(ordered)
	mid := len(ordered) / 2
	if len(ordered)%2 == 1 {
		return ordered[mid]
	}
	return (ordered[mid-1] + ordered[mid]) / 2
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func isHighPriority(p string) bool {
	return p == "高" || p == "楂" || p == "高优先级"
}

func containsAny(text string, keywords []string) bool {
	for _, k := range keywords {
		if k != "" && strings.Contains(text, k) {
			return true
		}
	}
	return false
}

func groupCategory(t data.Ticket) string { return t.Category }
func groupPriority(t data.Ticket) string { return t.Priority }
func groupChannel(t data.Ticket) string  { return t.Channel }

func toAnomalyTrend(trend []DailyTrend) []anomaly.DailyTrendInput {
	out := make([]anomaly.DailyTrendInput, 0, len(trend))
	for _, v := range trend {
		out = append(out, anomaly.DailyTrendInput{
			Date:               v.Date,
			Count:              v.Count,
			HighPriorityCount:  v.HighPriorityCount,
			UnresolvedCount:    v.UnresolvedCount,
			AvgResolutionHours: v.AvgResolutionHours,
			AvgSatisfaction:    v.AvgSatisfaction,
		})
	}
	return out
}

func toAnomalyGroups(groups []GroupStat) []anomaly.GroupInput {
	out := make([]anomaly.GroupInput, 0, len(groups))
	for _, v := range groups {
		out = append(out, anomaly.GroupInput{
			Name:                 v.Name,
			Count:                v.Count,
			Percent:              v.Percent,
			AvgResolutionHours:   v.AvgResolutionHours,
			AvgSatisfaction:      v.AvgSatisfaction,
			UnresolvedCount:      v.UnresolvedCount,
			HighPriorityCount:    v.HighPriorityCount,
			LowSatisfactionCount: v.LowSatisfactionCount,
		})
	}
	return out
}

func toAnomalyTopics(topics []TopicStat) []anomaly.TopicInput {
	out := make([]anomaly.TopicInput, 0, len(topics))
	for _, v := range topics {
		out = append(out, anomaly.TopicInput{
			Topic:     v.Topic,
			Count:     v.Count,
			TicketIDs: append([]string(nil), v.TicketIDs...),
			Evidence:  v.Evidence,
		})
	}
	return out
}
