package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type column struct {
	id, title        string
	width, minScreen int
}

var catalog = []column{
	{"source", "来源", 6, 48},
	{"project", "项目/会话", 10, 48},
	{"model", "模型", 22, 136},
	{"last", "最近活跃", 11, 48},
	{"span", "跨度", 6, 48},
	{"input", "输入", 8, 48},
	{"output", "输出", 8, 72},
	{"ttft", "平均 TTFT(ms)", 13, 72},
	{"hit", "命中率", 7, 80},
	{"records", "记录", 6, 88},
	{"start", "开始时间", 11, 100},
	{"session", "会话 ID", 10, 112},
	{"uncached", "未缓存输入", 10, 0},
	{"read", "缓存读取", 8, 0},
	{"write", "缓存写入", 8, 0},
	{"reasoning", "推理输出", 8, 0},
	{"p50", "P50(ms)", 9, 0},
	{"p95", "P95(ms)", 9, 0},
	{"max", "最大 TTFT(ms)", 13, 0},
}

func (col column) value(r *sessionSummary) string {
	if r == nil {
		return col.title
	}
	switch col.id {
	case "source":
		return r.Source
	case "project":
		if s := cleanID(r.Project); s != "" {
			return s
		}
		fallthrough
	case "session":
		return strings.TrimPrefix(cleanID(r.Session), "session_")
	case "model":
		names := modelNames(r)
		label := strings.Join(names, ", ")
		if len(names) > 1 && ansi.StringWidth(label) > col.width {
			suffix := fmt.Sprintf(" +%d", len(names)-1)
			return ansi.Truncate(names[0], col.width-len(suffix), "…") + suffix
		}
		return label
	case "last":
		return date(r.LastActivityAt, false)
	case "start":
		return date(r.StartedAt, false)
	case "span":
		return span(r.DurationMS)
	case "input":
		return tokens(r.Input)
	case "output":
		return tokens(r.Output)
	case "read":
		return tokens(r.Read)
	case "write":
		return tokens(r.Write)
	case "uncached":
		return tokens(r.Uncached)
	case "reasoning":
		return tokens(r.Reasoning)
	case "hit":
		return metric(r.Hit, 100, "%")
	case "records":
		return fmt.Sprint(r.Count)
	case "ttft":
		return metric(r.Mean, 1, "")
	case "p50":
		return metric(r.P50, 1, "")
	case "p95":
		return metric(r.P95, 1, "")
	case "max":
		return metric(r.Maximum, 1, "")
	}
	return "—"
}

type columnState struct {
	path            string
	selected, draft []string
	editing         bool
	cursor, page    int
	notice          string
}

func (m *menu) initColumns() {
	dir, err := os.UserConfigDir()
	if err != nil {
		m.notice = "无法定位配置目录"
		return
	}
	m.path = filepath.Join(dir, "usage-record", "columns.json")
	ids, err := loadColumns(m.path)
	if err != nil {
		m.notice = "列配置读取失败，已使用自动布局"
		return
	}
	for _, col := range catalog {
		if slices.Contains(ids, col.id) {
			m.selected = append(m.selected, col.id)
		}
	}
}

func (m menu) autoColumns() []string {
	var ids []string
	for _, c := range catalog {
		if c.minScreen > 0 && m.width >= c.minScreen {
			ids = append(ids, c.id)
		}
	}
	// Only automatic mode substitutes a hidden sort key.
	key := []string{"last", "start", "span", "records", "input", "output", "uncached", "hit", "ttft"}[m.order]
	if !slices.Contains(ids, key) {
		replace := "input"
		if key == "start" {
			replace = "last"
		}
		if i := slices.Index(ids, replace); i >= 0 {
			ids[i] = key
		}
	}
	return ids
}

func (m menu) layout() ([]column, int) {
	ids := m.selected
	if len(ids) == 0 {
		ids = m.autoColumns()
	}
	pages := [][]column{nil}
	remaining := m.width - 1
	for _, c := range catalog {
		if !slices.Contains(ids, c.id) {
			continue
		}
		if len(m.selected) == 0 && c.minScreen == 0 {
			c.title = "未缓存"
			c.width = 8
		}
		if len(m.selected) == 0 && c.id == "ttft" && m.width < 72 {
			c.title = "TTFT(ms)"
			c.width = 8
		}
		if remaining < c.width+1 {
			pages = append(pages, nil)
			remaining = m.width - 1
		}
		pages[len(pages)-1] = append(pages[len(pages)-1], c)
		remaining -= c.width + 1
	}
	cols := pages[min(m.page, len(pages)-1)]
	extra := m.width - 1
	for _, c := range cols {
		extra -= c.width + 1
	}
	for _, id := range []string{"model", "project", "session"} {
		for i, c := range cols {
			if c.id == id {
				add := min(extra, 24)
				cols[i].width += add
				extra -= add
			}
		}
	}
	return cols, len(pages)
}

func tableRow(cols []column, r *sessionSummary) string {
	fields := make([]string, len(cols))
	for i, col := range cols {
		fields[i] = cell(col.value(r), col.width)
	}
	return strings.TrimRight(strings.Join(fields, " "), " ")
}

func (m menu) editColumns(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc", "backspace", "c":
		m.editing = false
		m.notice = ""
	case "up", "k":
		m.cursor = (m.cursor + len(catalog) - 1) % len(catalog)
	case "down", "j":
		m.cursor = (m.cursor + 1) % len(catalog)
	case "a":
		m.draft = nil
		m.notice = ""
	case "space", " ":
		if m.draft == nil {
			m.draft = m.autoColumns()
		}
		id := catalog[m.cursor].id
		if i := slices.Index(m.draft, id); i >= 0 {
			if len(m.draft) == 1 {
				m.notice = "至少保留一列"
				return m, nil
			}
			m.draft = slices.Delete(m.draft, i, i+1)
		} else {
			m.draft = append(m.draft, id)
		}
		m.notice = ""
	case "enter":
		m.selected = m.draft
		m.page = 0
		m.editing = false
		m.notice = ""
		if m.path == "" || saveColumns(m.path, m.selected) != nil {
			m.notice = "列偏好仅本次生效，无法保存"
		}
	}
	return m, nil
}

func (m menu) columnMenu() string {
	ids := m.draft
	label := "自定义"
	if ids == nil {
		ids = m.autoColumns()
		label = "自动"
	}
	lines := []string{fmt.Sprintf("显示列 · %s   %d/%d", label, m.cursor+1, len(catalog))}
	size := max(1, m.height-3)
	start := m.cursor / size * size
	for i := start; i < min(start+size, len(catalog)); i++ {
		mark := "[ ] "
		if slices.Contains(ids, catalog[i].id) {
			mark = "[x] "
		}
		row := mark + catalog[i].title
		if i == m.cursor {
			row = "\033[7m› " + row + "\033[0m"
		} else {
			row = "  " + row
		}
		lines = append(lines, row)
	}
	return strings.Join(append(lines, m.notice, "↑↓选择  空格切换  a自动  Enter保存  Esc取消"), "\n")
}
