package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

var sources = []string{"", "codex", "kimi"}

type menu struct {
	all, rows               []*sessionSummary
	tab, pos, width, height int
	detail                  bool
}

func browse(rows []*sessionSummary) error {
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Input > rows[j].Input })
	_, err := tea.NewProgram(menu{all: rows, rows: rows, width: 80, height: 24}).Run()
	return err
}

func (m menu) Init() tea.Cmd { return nil }
func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = k.Width, k.Height
	case tea.KeyPressMsg:
		switch k.String() {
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

func (m menu) render() string {
	if m.width < 48 || m.height < 12 {
		return "请将终端放大到 48×12 以上 · q 退出"
	}
	tabs := []string{"全部", "Codex", "Kimi"}
	tabs[m.tab] = "[" + tabs[m.tab] + "]"
	lines := []string{fmt.Sprintf("\033[1;36mUsage Record\033[0m   %s   %d 会话", strings.Join(tabs, "  "), len(m.rows)), ""}
	if m.detail {
		r := m.rows[m.pos]
		lines = append(lines, r.Source+"  "+cleanID(r.Session),
			fmt.Sprintf("记录  %d    无效行  %d", r.Count, r.Skipped),
			fmt.Sprintf("输入  %s    输出  %s", tokens(r.Input), tokens(r.Output)),
			fmt.Sprintf("缓存读取  %s    写入  %s", tokens(r.Read), tokens(r.Write)),
			"缓存命中率  "+metric(r.Hit, 100, "%"),
			fmt.Sprintf("推理输出  %s", tokens(r.Reasoning)),
			fmt.Sprintf("平均 TTFT  %s    样本  %d", metric(r.Mean, 1, " ms"), r.TTFTCount),
			"", "Esc 返回    q 退出")
	} else {
		wide := m.width >= 72
		title := "  来源   会话            输入      命中"
		if wide {
			title += "       输出  平均 TTFT(ms)"
		}
		lines = append(lines, title)
		size := m.height - 5
		start := m.pos / size * size
		for i := start; i < min(start+size, len(m.rows)); i++ {
			r := m.rows[i]
			id := strings.TrimPrefix(cleanID(r.Session), "session_")
			id = ansi.Truncate(id, 10, "…")
			row := fmt.Sprintf("%-6s %-10s %11s %8s", r.Source, id, tokens(r.Input), metric(r.Hit, 100, "%"))
			if wide {
				row += fmt.Sprintf(" %10s %10s", tokens(r.Output), metric(r.Mean, 1, ""))
			}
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
		lines = append(lines, "", "↑↓ 选择  Tab 来源  Enter 详情  q 退出")
	}
	for i, l := range lines {
		lines[i] = ansi.Truncate(l, m.width, "…")
	}
	return strings.Join(lines, "\n")
}
