package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestColumnEditor(t *testing.T) {
	r := &sessionSummary{}
	r.Models = map[string]modelUsage{"first-model-with-a-long-name": {Calls: 3}, "second-model": {Calls: 1}}
	m := menu{width: 80, height: 12, rows: []*sessionSummary{r}}
	m.path = filepath.Join(t.TempDir(), "columns.json")
	press := func(key rune) { t.Helper(); next, _ := m.Update(tea.KeyPressMsg{Code: key}); m = next.(menu) }
	press('c')
	press(tea.KeySpace)
	press(tea.KeyEsc)
	if m.selected != nil || m.editing {
		t.Fatal("cancel should keep auto")
	}
	press('c')
	press(tea.KeySpace)
	press(tea.KeyEnter)
	ids, err := loadColumns(m.path)
	if err != nil || !slices.Contains(ids, "model") || !strings.Contains(m.render(), "+1") {
		t.Fatalf("saved %v: %v\n%s", ids, err, m.render())
	}
	press('m')
	if !strings.Contains(m.render(), "second-model") || !strings.Contains(m.render(), "first-model-with-a-long-name") {
		t.Fatal(m.render())
	}
	press(tea.KeyEsc)
	press(']')
	if m.page != 1 {
		t.Fatal(m.render())
	}
	press('[')
	press('c')
	press(tea.KeySpace)
	press(tea.KeyEsc)
	if !slices.Contains(m.selected, "model") {
		t.Fatal("cancel mutated applied columns")
	}
	press('c')
	press('a')
	press(tea.KeyEnter)
	ids, err = loadColumns(m.path)
	if err != nil || len(ids) != 0 || len(m.selected) != 0 {
		t.Fatal(ids, err)
	}
}

func TestColumnPages(t *testing.T) {
	m := menu{width: 48, height: 12}
	for _, c := range catalog {
		m.selected = append(m.selected, c.id)
	}
	var got []string
	for {
		cols, n := m.layout()
		if len(cols) == 0 || ansi.StringWidth(tableRow(cols, nil)) > 46 {
			t.Fatal(cols)
		}
		for _, c := range cols {
			got = append(got, c.id)
		}
		m.page++
		if m.page >= n {
			break
		}
	}
	if !slices.Equal(got, m.selected) {
		t.Fatal(got)
	}
	m.selected = []string{"model"}
	m.order = 5
	cols, _ := m.layout()
	if len(cols) != 1 || cols[0].id != "model" {
		t.Fatal(cols)
	}
	m.editing = true
	m.cursor = 2
	m.draft = slices.Clone(m.selected)
	next, _ := m.editColumns("space")
	if len(next.(menu).draft) != 1 {
		t.Fatal("last column must stay visible")
	}
}

func TestAutomaticLayoutFits(t *testing.T) {
	for width := 48; width <= 160; width++ {
		for order := range orders {
			m := menu{width: width, height: 12, order: order}
			cols, n := m.layout()
			if n != 1 || ansi.StringWidth(tableRow(cols, nil)) > width-2 {
				t.Fatalf("width=%d sort=%d pages=%d", width, order, n)
			}
		}
	}
}
