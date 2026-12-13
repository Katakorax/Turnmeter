package main

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var sources = []string{"", "codex", "kimi", "grok"}

type menu struct {
	all, rows               []*sessionSummary
	tab, pos, width, height int
	detail, sorting, asc    bool
	order, choice           int
}

func browse(rows []*sessionSummary) error {
	m := menu{all: rows, rows: rows, width: 80, height: 24}
	m.reorder()
	_, err := tea.NewProgram(m).Run()
	return err
}

func (m menu) Init() tea.Cmd { return nil }
func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = k.Width, k.Height
	case tea.KeyPressMsg:
		key := k.String()
		if m.sorting {
			switch key {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "esc", "backspace", "s":
				m.sorting = false
			case "up", "k":
				m.choice = (m.choice + len(orders) - 1) % len(orders)
			case "down", "j":
				m.choice = (m.choice + 1) % len(orders)
			case "enter":
				m.order = m.choice
				m.sorting = false
				m.reorder()
			}
			return m, nil
		}
		switch key {
		case "s":
			if !m.detail {
				m.sorting = true
				m.choice = m.order
			}
		case "r":
			if !m.detail {
				m.asc = !m.asc
				m.reorder()
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc", "backspace":
			m.detail = false
		case "enter":
			m.detail = len(m.rows) > 0
		case "up", "k":
			if !m.detail {
				m.pos = max(0, m.pos-1)
			}
		case "down", "j":
			if !m.detail && m.pos+1 < len(m.rows) {
				m.pos++
			}
		case "tab", "right", "left":
			delta := 1
			if k.String() == "left" {
				delta = -1
			}
			m.tab = (m.tab + delta + len(sources)) % len(sources)
			m.pos, m.detail, m.rows = 0, false, nil
			for _, r := range m.all {
				if m.tab == 0 || r.Source == sources[m.tab] {
					m.rows = append(m.rows, r)
				}
			}
			m.reorder()
		}
	}
	return m, nil
}

func tokens(n int64) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	units := []string{"K", "M", "B"}
	value := float64(n) / 1000
	i := 0
	// Promote values that round to 1000 at two decimal places.
	for value >= 999.995 && i < len(units)-1 {
		value /= 1000
		i++
	}
	number := fmt.Sprintf("%.2f", value)
	return strings.TrimRight(strings.TrimRight(number, "0"), ".") + units[i]
}

func metric(v *float64, scale float64, unit string) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf("%.1f%s", *v*scale, unit)
}

func cleanID(id string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, id)
}

func (m menu) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func date(t *time.Time, full bool) string {
	if t == nil {
		return "—"
	}
	if full {
		return t.Local().Format("2006-01-02 15:04:05")
	}
	return t.Local().Format("01-02 15:04")
}

func span(ms *int64) string {
	if ms == nil {
		return "—"
	}
	s := *ms / 1000
	switch {
	case s >= 86400:
		return fmt.Sprintf("%dd%02dh", s/86400, s/3600%24)
	case s >= 3600:
		return fmt.Sprintf("%dh%02dm", s/3600, s/60%60)
	case s >= 60:
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

func cell(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}

func (m menu) tableRow(r *sessionSummary) string {
	fields := []string{"来源", "项目/会话", "最近活跃", "跨度", "输入", "输出", "平均 TTFT(ms)", "命中率", "记录", "开始时间", "会话 ID"}
	if r != nil {
		id := strings.TrimPrefix(cleanID(r.Session), "session_")
		project := cleanID(r.Project)
		if project == "" {
			project = id
		}
		fields = []string{r.Source, project, date(r.LastActivityAt, false), span(r.DurationMS), tokens(r.Input), tokens(r.Output), metric(r.Mean, 1, ""), metric(r.Hit, 100, "%"), fmt.Sprint(r.Count), date(r.StartedAt, false), id}
	}
	widths := []int{5, 10, 11, 6, 8, 8, 13, 7, 6, 11, 10}
	n := 5
	if m.width >= 72 {
		n = 7
	}
	if m.width >= 80 {
		n = 8
	}
	if m.width >= 88 {
		n = 9
	}
	if m.width >= 100 {
		n = 10
	}
	if m.width >= 112 {
		n = 11
	}
	// Keep the selected metric visible even on narrow terminals.
	switch {
	case m.order == 1 && n < 10:
		fields[2] = fields[9]
	case m.order == 3 && n < 9:
		fields[4] = fields[8]
	case m.order == 5 && n < 6:
		fields[4] = fields[5]
	case m.order == 6:
		fields[4] = "未缓存"
		if r != nil {
			fields[4] = tokens(r.Uncached)
		}
	case m.order == 7 && n < 8:
		fields[4] = fields[7]
	case m.order == 8 && n < 7:
		fields[4] = "TTFT(ms)"
		if r != nil {
			fields[4] = fields[6]
		}
	}
	used := 1
	for _, w := range widths[:n] {
		used += w + 1
	}
	widths[1] += min(16, m.width-used)
	for i, w := range widths[:n] {
		fields[i] = cell(fields[i], w)
	}
	return strings.TrimRight(strings.Join(fields[:n], " "), " ")
}

func (m menu) render() string {
	if m.width < 48 || m.height < 12 {
		return "请将终端放大到 48×12 以上 · q 退出"
	}
	if m.sorting {
		lines := []string{"排序字段"}
		for i, name := range orders {
			if i == m.choice {
				name = "› " + name
			} else {
				name = "  " + name
			}
			lines = append(lines, name)
		}
		return strings.Join(append(lines, "", "↑↓ 选择   Enter 确认   Esc 返回"), "\n")
	}
	tabs := []string{"全部", "Codex", "Kimi", "Grok"}
	tabs[m.tab] = "[" + tabs[m.tab] + "]"
	header := fmt.Sprintf("\033[1;36mUsage Record\033[0m   %s   %d 会话", strings.Join(tabs, "  "), len(m.rows))
	lines := []string{header}
	if m.detail {
		r := m.rows[m.pos]
		if r.Source == "grok" {
			lines[0] = fmt.Sprintf("Grok Build   %d 轮   %d 次模型调用", r.TurnCount, r.ModelCalls)
		}
		lines = append(lines, r.Source+"  "+cleanID(r.Session),
			"项目  "+cleanID(r.Project+"  "+r.Model),
			"开始  "+date(r.StartedAt, true),
			"活跃  "+date(r.LastActivityAt, true)+"   跨度 "+span(r.DurationMS),
			fmt.Sprintf("记录 %d   无效行 %d   命中率 %s", r.Count, r.Skipped, metric(r.Hit, 100, "%")),
			fmt.Sprintf("输入 %s   输出 %s   推理 %s", tokens(r.Input), tokens(r.Output), tokens(r.Reasoning)),
			fmt.Sprintf("缓存读取 %s   写入 %s", tokens(r.Read), tokens(r.Write)),
			"未缓存输入 "+tokens(r.Uncached),
			fmt.Sprintf("平均 TTFT %s   样本 %d", metric(r.Mean, 1, " ms"), r.TTFTCount),
			fmt.Sprintf("ms  P50 %s  P95 %s  最大 %s", metric(r.P50, 1, ""), metric(r.P95, 1, ""), metric(r.Maximum, 1, "")),
			"Esc 返回    q 退出")
	} else {
		arrow := "↓"
		if m.asc {
			arrow = "↑"
		}
		lines = append(lines, "排序  "+orders[m.order]+" "+arrow, "  "+m.tableRow(nil))
		size := m.height - 5
		start := m.pos / size * size
		for i := start; i < min(start+size, len(m.rows)); i++ {
			row := m.tableRow(m.rows[i])
			if i == m.pos {
				row = "\033[7m› " + row + "\033[0m"
			} else {
				row = "  " + row
			}
			lines = append(lines, row)
		}
		if len(m.all) == 0 {
			lines = append(lines, "暂无会话，请检查日志路径")
		} else if len(m.rows) == 0 {
			lines = append(lines, "当前来源暂无会话，按 Tab 切换来源")
		}
		lines = append(lines, "", "↑↓选  Tab来源  s排序  r反转  Enter详情  q退出")
	}
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, m.width, "…")
	}
	return strings.Join(lines, "\n")
}
