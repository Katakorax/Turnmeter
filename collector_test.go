package main

import (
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
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*Summary{}}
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
