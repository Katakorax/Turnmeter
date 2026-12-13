package main

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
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
