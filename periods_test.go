package main

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestPeriodAttribution(t *testing.T) {
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.FixedZone("SGT", 8*3600))
	p := newPeriodReport(now)
	c := collector{seen: map[string]bool{}, periods: p}
	add := func(src, id, key string, at time.Time, input, read int64, ttft *float64) {
		r := Record{Source: src, Session: id, Usage: Usage{Input: input, Read: read}, TTFT: ttft}
		if !at.IsZero() {
			r.Timestamp = at.UTC().Format(time.RFC3339Nano)
		}
		if err := c.record(r, key); err != nil {
			t.Fatal(err)
		}
	}
	a, b := 100., 300.
	add("kimi", "s/main", "1", p.starts[0], 10, 5, &a)
	add("kimi", "s/main", "1", p.starts[0], 10, 5, &a)
	add("kimi", "s/sub", "2", now, 90, 15, &b)
	add("codex", "s", "3", now, 100, 80, nil)
	add("kimi", "s/main", "4", p.starts[0].Add(-time.Second), 1, 0, nil)
	add("kimi", "s/main", "5", p.starts[1], 2, 0, nil)
	add("grok", "s", "6", p.starts[2], 4, 0, nil)
	add("grok", "s", "7", p.starts[2].Add(-time.Second), 8, 0, nil)
	add("grok", "s", "snapshot", now, 16, 0, nil)
	add("codex", "s", "8", time.Time{}, 32, 0, nil)
	add("codex", "s", "9", now.Add(time.Second), 64, 0, nil)
	totals := p.totals[""]
	for i, want := range []int64{200, 203, 207} {
		if totals[i].Input != want {
			t.Errorf("period %d: %+v", i, totals[i])
		}
	}
	m := totals[0]
	if m.Count != 3 || len(m.sessions) != 2 || *m.Hit != 0.5 || m.TTFTCount != 2 || *m.Mean != 200 || p.totals["kimi"][0].Input != 100 || p.excluded[""] != 3 || c.summary.Input != 327 {
		t.Fatal(m, p.excluded, c.summary)
	}
}

func TestPeriodMenu(t *testing.T) {
	m := menu{width: 48, height: 12, periods: newPeriodReport(time.Now())}
	press := func(key rune) { next, _ := m.Update(tea.KeyPressMsg{Code: key}); m = next.(menu) }
	press('p')
	for _, want := range []string{"MTD", "Week", "Month"} {
		if !strings.Contains(m.render(), want) {
			t.Fatal(m.render())
		}
	}
	press(tea.KeyTab)
	if !strings.Contains(m.render(), "[Codex]") {
		t.Fatal(m.render())
	}
	for range 12 {
		press(tea.KeyDown)
	}
	view := m.render()
	if !strings.Contains(view, "TTFT 样本") || strings.Count(view, "\n") >= m.height {
		t.Fatal(view)
	}
	for _, line := range strings.Split(view, "\n") {
		if ansi.StringWidth(line) > m.width {
			t.Fatal(line)
		}
	}
	press(tea.KeyEsc)
	if m.overview || m.tab != 1 {
		t.Fatal(m)
	}
}
