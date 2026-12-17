package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClaudeUsage(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "proj-dir")
	sub := filepath.Join(dir, "parent", "subagents")
	if err := os.MkdirAll(sub, 0700); err != nil {
		t.Fatal(err)
	}
	parent := `{"type":"user","timestamp":"2026-12-01T00:00:00Z","sessionId":"sess-1","cwd":"/work/demo","uuid":"u1"}
{"type":"assistant","timestamp":"2026-12-01T00:00:01Z","sessionId":"sess-1","requestId":"req-a","uuid":"a1","cwd":"/work/demo","message":{"id":"msg-a","model":"claude-x","content":[{"type":"text","text":"secret"}],"usage":{"input_tokens":2,"cache_creation_input_tokens":3,"cache_read_input_tokens":5,"output_tokens":7}}}
{"type":"assistant","timestamp":"2026-12-01T00:00:02Z","sessionId":"sess-1","requestId":"req-a","uuid":"a2","message":{"id":"msg-a","model":"claude-x","usage":{"input_tokens":2,"cache_creation_input_tokens":3,"cache_read_input_tokens":5,"output_tokens":7}}}
{"type":"assistant","timestamp":"2026-12-01T00:00:03Z","sessionId":"sess-1","requestId":"req-s","uuid":"s1","message":{"id":"msg-s","model":"<synthetic>","usage":{"input_tokens":9,"output_tokens":9}}}
{"type":"assistant","timestamp":"2026-12-01T00:00:04Z","sessionId":"sess-1","requestId":"req-z","uuid":"z1","message":{"id":"msg-z","model":"claude-x","usage":{"input_tokens":0,"cache_creation_input_tokens":0,"cache_read_input_tokens":0,"output_tokens":0}}}
{"type":"assistant","timestamp":"2026-12-01T00:00:05Z","sessionId":"sess-1","uuid":"think-1","message":{"id":"msg-t","model":"claude-y","usage":{"input_tokens":1,"output_tokens":4,"output_tokens_details":{"thinking_tokens":11}}}}
{`
	side := `{"type":"assistant","timestamp":"2026-12-01T00:01:00Z","sessionId":"sess-1","isSidechain":true,"requestId":"req-b","uuid":"b1","message":{"id":"msg-b","model":"claude-x","content":"hidden","usage":{"input_tokens":8,"cache_read_input_tokens":2,"output_tokens":1}}}
{"type":"system","timestamp":"2026-12-02T00:00:00Z","sessionId":"sess-1"}
`
	if err := os.WriteFile(filepath.Join(dir, "parent.jsonl"), []byte(parent), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "agent.jsonl"), []byte(side), 0600); err != nil {
		t.Fatal(err)
	}
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	if err := c.walk("claude", root); err != nil {
		t.Fatal(err)
	}
	c.finish()
	if len(c.rows) != 1 {
		t.Fatalf("sessions = %d, want 1", len(c.rows))
	}
	r := c.rows[0]
	if r.Source != "claude" || r.Session != "sess-1" {
		t.Fatalf("key = %+v", r.sessionKey)
	}
	// msg-a once (10 input, 7 output), thinking (1+4), sidechain msg-b (10 input, 1 output). Duplicate msg-b in the parent is the same request.
	if r.Count != 3 || r.Input != 21 || r.Output != 12 || r.Read != 7 || r.Write != 3 || r.Reasoning != 11 || r.Uncached != 11 {
		t.Fatalf("usage = count %d in %d out %d read %d write %d reason %d uncached %d", r.Count, r.Input, r.Output, r.Read, r.Write, r.Reasoning, r.Uncached)
	}
	if r.Skipped != 1 || r.TTFTCount != 0 || r.Mean != nil || r.Project != "demo" || *r.DurationMS != 60000 {
		t.Fatalf("meta skipped %d ttft %d project %q duration %v", r.Skipped, r.TTFTCount, r.Project, r.DurationMS)
	}
	if r.Model != "mixed" || r.ModelCalls != 3 || r.Models["claude-y"].Reasoning != 11 || r.Models["claude-y"].Output != 4 || r.Models["claude-x"].Calls != 2 {
		t.Fatalf("models = %+v calls %d", r.Models, r.ModelCalls)
	}
	if c.summary.Count != 3 || c.summary.Reasoning != 11 || c.summary.Output != 12 {
		t.Fatal(c.summary)
	}
}
