package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshots(t *testing.T) {
	const event = `{"type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":10,"cached_input_tokens":8,"output_tokens":2},"total_token_usage":{"input_tokens":10,"output_tokens":2}}}}` + "\n"
	c := collector{seen: map[string]bool{}}
	next := strings.Replace(event, `"total_token_usage":{"input_tokens":10`, `"total_token_usage":{"input_tokens":20`, 1)
	for _, session := range []string{"a", "a", "b"} {
		if err := c.scan("codex", session, strings.NewReader(event+event+next+"{")); err != nil {
			t.Fatal(err)
		}
	}
	s := c.summary
	if s.Count != 4 || s.Input != 40 || s.Output != 8 || s.Mean != nil || s.Skipped != 3 || *s.Hit != 0.8 {
		t.Fatal(s)
	}
}

func TestKimi(t *testing.T) {
	const data = `{"time":123,"event":{"type":"step.end","uuid":"a","llmFirstTokenLatencyMs":125,"usage":{"inputOther":1,"inputCacheRead":8,"inputCacheCreation":1,"output":2}}}
{"time":456,"event":{"type":"step.end","uuid":"b","usage":{"inputOther":30,"output":4}}}
`
	c := collector{seen: map[string]bool{}}
	if err := c.scan("kimi", "session", strings.NewReader(data+data)); err != nil {
		t.Fatal(err)
	}
	s := c.summary
	if s.Count != 2 || s.Input != 40 || s.Output != 6 || s.Write != 1 || s.TTFTCount != 1 || *s.Mean != 125 || *s.Hit != 0.2 {
		t.Fatal(s)
	}
}

func TestSessionGroups(t *testing.T) {
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	const step = `{"event":{"type":"step.end","uuid":"x","llmFirstTokenLatencyMs":50,"usage":{"inputOther":2,"inputCacheRead":8}}}`
	for _, s := range []string{"a/main", "a/main", "a/sub", "b/main"} {
		if err := c.scan("kimi", s, strings.NewReader(step)); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.scan("codex", "file", strings.NewReader("{\"type\":\"session_meta\",\"payload\":{\"id\":\"a\"}}\n{")); err != nil {
		t.Fatal(err)
	}
	if len(c.rows) != 3 || c.rows[0].Count != 2 || c.rows[0].Input != 20 || *c.rows[0].Hit != 0.8 || c.rows[0].TTFTCount != 2 || c.rows[1].Count != 1 || c.rows[2].Session != "a" || c.rows[2].Skipped != 1 {
		t.Fatal(c.groups)
	}
}

func TestSessionActivity(t *testing.T) {
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	const data = `{"type":"session_meta","timestamp":"2026-12-01T12:00:00Z","payload":{"id":"a","cwd":"/private/sample"}}
{"type":"event_msg","timestamp":"2026-12-01T12:00:02Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":10,"cached_input_tokens":4,"cache_write_input_tokens":1},"total_token_usage":{"input_tokens":10}}}}
{"type":"event_msg","timestamp":"2026-12-01T12:01:00Z","payload":{"type":"task_complete"}}
{"type":"event_msg","timestamp":"2026-12-01T12:02:00Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":10},"total_token_usage":{"input_tokens":10}}}}`
	if err := c.scan("codex", "file", strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	c.finish()
	r := c.rows[0]
	if len(c.rows) != 1 || r.Project != "sample" || r.Count != 1 || r.Uncached != 5 || *r.DurationMS != 60000 || r.P50 != nil {
		t.Fatal(r)
	}
}

func TestKimiSessionMetadata(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "session_a", "agents", "main")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	data := `{"type":"turn.prompt","time":1000}
{"time":2000,"event":{"type":"step.end","uuid":"1","llmFirstTokenLatencyMs":50,"usage":{"inputOther":20}}}
{"time":3000,"event":{"type":"step.end","uuid":"2","llmFirstTokenLatencyMs":150,"usage":{"inputOther":30}}}
{"time":9000,"type":"changeNotifier.snapshot"}`
	if err := os.WriteFile(filepath.Join(dir, "wire.jsonl"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "session_a", "state.json"), []byte(`{"cwd":"/private/demo","title":"secret"}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	if err := c.walk("kimi", root); err != nil {
		t.Fatal(err)
	}
	c.finish()
	r := c.rows[0]
	if r.Project != "demo" || *r.DurationMS != 2000 || *r.P50 != 50 || *r.P95 != 150 || *r.Maximum != 150 || *r.Mean != 100 {
		t.Fatal(r)
	}
}
