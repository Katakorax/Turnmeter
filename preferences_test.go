package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestColumnPreferences(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	path := filepath.Join(dir, "test", "columns.json")
	if ids, err := loadColumns(path); err != nil || ids != nil {
		t.Fatal(ids, err)
	}
	m := menu{}
	m.initColumns()
	if err := saveColumns(m.path, []string{"model", "source", "model", "obsolete"}); err != nil {
		t.Fatal(err)
	}
	next := menu{}
	next.initColumns()
	if !slices.Equal(next.selected, []string{"source", "model"}) {
		t.Fatal(next.selected)
	}
	if err := os.WriteFile(m.path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	bad := menu{}
	bad.initColumns()
	if len(bad.selected) > 0 || bad.notice == "" {
		t.Fatal(bad)
	}
}
