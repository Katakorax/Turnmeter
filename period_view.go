package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

var periodLabels = []string{"会话数", "记录数", "输入", "输出", "缓存命中率", "TTFT 均值", "总 Token", "缓存读取", "缓存写入", "未缓存输入", "推理输出", "TTFT 样本"}

func periodValues(t periodTotal) []string {
	return []string{strconv.Itoa(len(t.sessions)), strconv.Itoa(t.Count), tokens(t.Input), tokens(t.Output), metric(t.Hit, 100, "%"), metric(t.Mean, 1, "ms"), tokens(t.Input + t.Output), tokens(t.Read), tokens(t.Write), tokens(t.Uncached), tokens(t.Reasoning), strconv.Itoa(t.TTFTCount)}
}

func (m menu) maxScroll() int { return max(0, len(periodLabels)-max(1, m.height-6)) }

func (m menu) renderPeriods() string {
	p := m.periods
	source := sources[m.tab]
	tabs := []string{"全部", "Codex", "Kimi", "Grok"}
	tabs[m.tab] = "[" + tabs[m.tab] + "]"
	width := min(20, (m.width-12)/3)
	row := func(label string, values [3]string) string {
		line := cell(label, 12)
		for _, s := range values {
			s = ansi.Truncate(s, width-1, "…")
			line += strings.Repeat(" ", width-ansi.StringWidth(s)) + s
		}
		return line
	}
	var dates [3]string
	var data [3][]string
	for i, t := range p.totals[source] {
		dates[i] = p.starts[i].Format("01-02")
		data[i] = periodValues(t)
	}
	lines := []string{
		"\033[1;36m用量汇总\033[0m   " + strings.Join(tabs, "  "),
		"截至 " + p.now.Format("2006-01-02 15:04 MST"),
		"\033[1m" + row("周期", [3]string{"MTD", "Week · 7d", "Month · 30d"}) + "\033[0m",
		row("起始日期", dates),
	}
	offset := min(m.scroll, m.maxScroll())
	end := min(len(periodLabels), offset+m.height-6)
	for i := offset; i < end; i++ {
		lines = append(lines, row(periodLabels[i], [3]string{data[0][i], data[1][i], data[2][i]}))
	}
	note := "含今天 · 各周期重叠"
	if n := p.excluded[source]; n > 0 {
		note += fmt.Sprintf(" · 未归入 %d 条", n)
	}
	help := "Tab 来源   p/Esc 返回   q 退出"
	if m.maxScroll() > 0 {
		help = fmt.Sprintf("↑↓ %d-%d/%d  ", offset+1, end, len(periodLabels)) + help
	}
	return strings.Join(append(lines, note, help), "\n")
}
