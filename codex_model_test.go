package main

import (
	"strings"
	"testing"
)

func TestCodexModel(t *testing.T) {
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	const data = `{"type":"session_meta","timestamp":"2026-12-01T12:00:00Z","payload":{"id":"codex-sess"}}
{"type":"turn_context","timestamp":"2026-12-01T12:00:01Z","payload":{"model":"model-a"}}
{"type":"event_msg","timestamp":"2026-12-01T12:00:02Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":10,"cached_input_tokens":2,"output_tokens":1},"total_token_usage":{"input_tokens":100,"cached_input_tokens":20,"output_tokens":5}}}}
{"type":"event_msg","timestamp":"2026-12-01T12:00:03Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0,"output_tokens":0},"total_token_usage":{"input_tokens":100,"cached_input_tokens":20,"output_tokens":5}}}}
{"type":"turn_context","timestamp":"2026-12-01T12:00:10Z","payload":{"model":"model-b"}}
{"type":"event_msg","timestamp":"2026-12-01T12:00:11Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":0,"output_tokens":0},"total_token_usage":{"input_tokens":100,"cached_input_tokens":20,"output_tokens":5}}}}
{"type":"event_msg","timestamp":"2026-12-01T12:00:12Z","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":15,"cached_input_tokens":4,"output_tokens":2},"total_token_usage":{"input_tokens":115,"cached_input_tokens":24,"output_tokens":7}}}}
`
	if err := c.scan("codex", "file", strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	c.finish()

	if c.summary.Count != 2 || c.summary.Input != 25 || c.summary.Output != 3 || c.summary.Skipped != 0 {
		t.Fatalf("summary = %+v, want 2 deduped records and 25 input / 3 output", c.summary)
	}
	if len(c.rows) != 1 {
		t.Fatalf("sessions = %d, want 1", len(c.rows))
	}
	row := c.rows[0]
	if row.Source != "codex" || row.Session != "codex-sess" || row.Count != 2 {
		t.Fatalf("row key/count = %+v / %d, want codex/codex-sess with 2 records", row.sessionKey, row.Count)
	}
	if row.Model != "mixed" {
		t.Fatalf("row.Model = %q, want mixed", row.Model)
	}
	if row.ModelCalls != 2 {
		t.Fatalf("row.ModelCalls = %d, want 2", row.ModelCalls)
	}
	wantA := modelUsage{Usage: Usage{Input: 10, Read: 2, Output: 1}, Calls: 1}
	wantB := modelUsage{Usage: Usage{Input: 15, Read: 4, Output: 2}, Calls: 1}
	if row.Models == nil {
		t.Fatal("row.Models is nil")
	}
	if row.Models["model-a"] != wantA {
		t.Fatalf("model-a usage = %+v, want %+v", row.Models["model-a"], wantA)
	}
	if row.Models["model-b"] != wantB {
		t.Fatalf("model-b usage = %+v, want %+v", row.Models["model-b"], wantB)
	}
}
