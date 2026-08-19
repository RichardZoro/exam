package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/RichardZoro/exam/0111/internal/stats"
)

func Write(dir string, analysis stats.Analysis) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	md := buildMarkdown(analysis)
	j, err := json.MarshalIndent(analysis, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(md), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "report.json"), j, 0o644); err != nil {
		return err
	}
	return nil
}

func buildMarkdown(a stats.Analysis) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# 客服工单趋势分析报告\n\n")
	fmt.Fprintf(&b, "- 数据源：`%s`\n", a.SourceFile)
	fmt.Fprintf(&b, "- 生成时间：%s\n", a.GeneratedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "- 工单总数：%d\n", a.TotalTickets)
	fmt.Fprintf(&b, "- 时间范围：%s ~ %s\n\n", a.DateRange.Start, a.DateRange.End)

	b.WriteString("## 关键结论\n")
	fmt.Fprintf(&b, "- 未解决工单：%d，未解决率 %.1f%%\n", a.Overview.UnresolvedCount, a.Overview.UnresolvedRate)
	fmt.Fprintf(&b, "- 平均处理时长：%.2f 小时，最长阈值 %.2f 小时\n", a.Overview.AvgResolutionHours, a.Overview.LongTicketThresholdHour)
	fmt.Fprintf(&b, "- 平均满意度：%.2f，低满意度工单 %d 单\n\n", a.Overview.AvgSatisfaction, a.Overview.LowSatisfactionCount)

	b.WriteString("## 时间趋势\n")
	b.WriteString("| 日期 | 工单数 | 高优先级 | 未解决 | 平均处理时长 | 平均满意度 |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: |\n")
	for _, v := range a.Trend {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %.2f | %.2f |\n", v.Date, v.Count, v.HighPriorityCount, v.UnresolvedCount, v.AvgResolutionHours, v.AvgSatisfaction)
	}
	b.WriteString("\n## 分类分布\n")
	writeGroupTable(&b, a.Categories)
	b.WriteString("\n## 优先级分布\n")
	writeGroupTable(&b, a.Priorities)
	b.WriteString("\n## 渠道分布\n")
	writeGroupTable(&b, a.Channels)

	b.WriteString("\n## 异常信号\n")
	if len(a.Anomalies) == 0 {
		b.WriteString("暂无明显异常。\n")
	} else {
		b.WriteString("| 严重度 | 维度 | 标题 | 证据 | 建议 |\n")
		b.WriteString("| --- | --- | --- | --- | --- |\n")
		for _, s := range a.Anomalies {
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", s.Severity, s.Dimension, escapeTable(s.Title), escapeTable(s.Evidence), escapeTable(s.Recommendation))
		}
	}

	b.WriteString("\n## 重复主题\n")
	if len(a.RepeatTopics) == 0 {
		b.WriteString("未识别到稳定重复主题。\n")
	} else {
		b.WriteString("| 主题 | 数量 | 代表工单 |\n")
		b.WriteString("| --- | ---: | --- |\n")
		for _, t := range a.RepeatTopics {
			fmt.Fprintf(&b, "| %s | %d | %s |\n", t.Topic, t.Count, strings.Join(t.TicketIDs, ", "))
		}
	}

	b.WriteString("\n## 未解决工单\n")
	writeTicketTable(&b, a.UnresolvedTickets)

	b.WriteString("\n## 长耗时工单\n")
	writeTicketTable(&b, a.LongestTickets)

	b.WriteString("\n## 低满意度工单\n")
	writeTicketTable(&b, a.LowSatisfactionTickets)

	b.WriteString("\n## 管理建议\n")
	for _, item := range a.Recommendations {
		fmt.Fprintf(&b, "- %s\n", item)
	}
	b.WriteString("\n")
	return b.String()
}

func writeGroupTable(b *bytes.Buffer, groups []stats.GroupStat) {
	b.WriteString("| 项目 | 数量 | 占比 | 平均时长 | 平均满意度 | 未解决 | 高优先级 | 低满意 |\n")
	b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, g := range groups {
		fmt.Fprintf(b, "| %s | %d | %.1f%% | %.2f | %.2f | %d | %d | %d |\n", g.Name, g.Count, g.Percent, g.AvgResolutionHours, g.AvgSatisfaction, g.UnresolvedCount, g.HighPriorityCount, g.LowSatisfactionCount)
	}
}

func writeTicketTable(b *bytes.Buffer, tickets []stats.TicketBrief) {
	if len(tickets) == 0 {
		b.WriteString("无。\n")
		return
	}
	b.WriteString("| 工单 | 创建时间 | 分类 | 优先级 | 渠道 | 时长 | 满意度 | 状态 | 说明 |\n")
	b.WriteString("| --- | --- | --- | --- | --- | ---: | ---: | --- | --- |\n")
	for _, t := range tickets {
		status := "已解决"
		if !t.IsResolved {
			status = "未解决"
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s | %.2f | %.2f | %s | %s |\n", t.TicketID, t.CreatedAt, t.Category, t.Priority, t.Channel, t.ResolutionTimeHours, t.Satisfaction, status, escapeTable(t.Summary))
	}
}

func escapeTable(v string) string {
	v = strings.ReplaceAll(v, "|", "\\|")
	return v
}
