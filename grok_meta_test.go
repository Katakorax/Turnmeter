package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGrokMetaMissing(t *testing.T) {
	dir := t.TempDir()
	started, cwd := grokMeta(dir)
	if !started.IsZero() || cwd != "" {
		t.Fatalf("got started=%v cwd=%q", started, cwd)
	}
}

func TestGrokMetaValid(t *testing.T) {
	dir := t.TempDir()
	const ms = int64(1_700_000_000_000)
	meta := `{"createdAtMs":1700000000000,"workspacePaths":["","/proj/a","/proj/b"]}`
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	started, cwd := grokMeta(dir)
	want := time.UnixMilli(ms).UTC()
	if !started.Equal(want) || cwd != "/proj/a" {
		t.Fatalf("got started=%v cwd=%q", started, cwd)
	}
}

func TestGrokMetaInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	started, cwd := grokMeta(dir)
	if !started.IsZero() || cwd != "" {
		t.Fatalf("got started=%v cwd=%q", started, cwd)
	}
}

func TestGrokMetaSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.json")
	if err := os.WriteFile(target, []byte(`{"createdAtMs":1,"workspacePaths":["/x"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "meta.json")); err != nil {
		t.Fatal(err)
	}
	started, cwd := grokMeta(dir)
	if !started.IsZero() || cwd != "" {
		t.Fatalf("symlink should be ignored: started=%v cwd=%q", started, cwd)
	}
}

func TestGrokMetaTooLarge(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "meta.json")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(make([]byte, grokMetaMaxBytes+1)); err != nil {
		t.Fatal(err)
	}
	f.Close()
	started, cwd := grokMeta(dir)
	if !started.IsZero() || cwd != "" {
		t.Fatalf("oversize should be ignored: started=%v cwd=%q", started, cwd)
	}
}

func TestGrokMetaAllEmptyPaths(t *testing.T) {
	dir := t.TempDir()
	meta := `{"createdAtMs":42,"workspacePaths":["",""]}`
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	started, cwd := grokMeta(dir)
	if started.UnixMilli() != 42 || cwd != "" {
		t.Fatalf("got started=%v cwd=%q", started, cwd)
	}
}
