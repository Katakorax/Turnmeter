package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func TestMenu(t *testing.T) {
	rows := []*sessionSummary{{sessionKey: sessionKey{"codex", "first"}}, {sessionKey: sessionKey{"codex", "second"}}}
	m := menu{all: rows, rows: rows, width: 48, height: 12}
	press := func(code rune) { next, _ := m.Update(tea.KeyPressMsg{Code: code}); m = next.(menu) }
	press(tea.KeyDown)
	press(tea.KeyEnter)
	if !m.detail || !strings.Contains(m.render(), "second") {
		t.Fatal(m.render())
	}
	press(tea.KeyEsc)
	if m.detail || m.pos != 1 {
		t.Fatal(m)
	}
	press(tea.KeyTab)
	press(tea.KeyTab)
	press(tea.KeyEnter)
	if m.detail || m.pos != 0 || !strings.Contains(m.render(), "当前来源暂无会话") {
		t.Fatal(m.render())
	}
	press(tea.KeyTab)
	if sources[m.tab] != "grok" {
		t.Fatal(m.tab)
	}
	press(tea.KeyTab)
	if sources[m.tab] != "claude" {
		t.Fatal(m.tab)
	}
	press(tea.KeyTab)
	if len(m.rows) != 2 {
		t.Fatal(m)
	}
	for _, line := range strings.Split(m.render(), "\n") {
		if ansi.StringWidth(line) > 48 {
			t.Fatal(line)
		}
	}
}

func TestMenuWidth(t *testing.T) {
	for _, width := range []int{71, 72} {
		m := menu{width: width, height: 12}
		if strings.Contains(m.render(), "TTFT(ms)") != (width >= 72) {
			t.Errorf("unexpected columns at width %d", width)
		}
	}
}

func TestTokenDisplay(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1K", 12500: "12.5K", 999999: "1M", 1234567: "1.23M", 1000000000: "1B"} {
		if got := tokens(n); got != want {
			t.Errorf("tokens(%d) = %s, want %s", n, got, want)
		}
	}
	r := &sessionSummary{}
	r.Input, r.Output = 1234567, 12500
	for _, detail := range []bool{false, true} {
		m := menu{rows: []*sessionSummary{r}, width: 72, height: 12, detail: detail}
		if view := m.render(); !strings.Contains(view, "1.23M") || !strings.Contains(view, "12.5K") {
			t.Fatal(view)
		}
	}
}

func TestSortMenu(t *testing.T) {
	a, b, unknown := &sessionSummary{}, &sessionSummary{}, &sessionSummary{}
	a.observe(time.Unix(100, 0), "")
	b.observe(time.Unix(200, 0), "")
	rows := []*sessionSummary{unknown, a, b}
	m := menu{all: rows, rows: rows, width: 112, height: 15}
	m.reorder()
	if m.rows[0] != b || m.rows[2] != unknown {
		t.Fatal("latest first")
	}
	press := func(code rune) { next, _ := m.Update(tea.KeyPressMsg{Code: code}); m = next.(menu) }
	press('r')
	if m.rows[0] != a || m.rows[2] != unknown {
		t.Fatal("missing timestamp must remain last")
	}
	press('s')
	press(tea.KeyUp)
	press(tea.KeyEnter)
	if m.sorting || m.order != 8 {
		t.Fatal("expected TTFT sort")
	}
	for _, width := range []int{48, 72, 96, 112, 144} {
		m.width = width
		for _, line := range strings.Split(m.render(), "\n") {
			if ansi.StringWidth(line) > width {
				t.Fatal(line)
			}
		}
	}
}
