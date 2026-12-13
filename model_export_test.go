package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestKimiModelExportBoundaries(t *testing.T) {
	const data = `{"type":"usage.record","usageScope":"session","model":"summary","usage":{"output":1}}
{"event":{"type":"step.end","uuid":"a","usage":{"output":1}}}
{"type":"usage.record","agentId":"a","model":"other","usage":{"output":1}}
{"agentId":"b","event":{"type":"step.end","uuid":"b","usage":{"output":1}}}
{"type":"usage.record","model":"one","usage":{"output":1}}
{"type":"usage.record","model":"two","usage":{"output":1}}
{"event":{"type":"step.end","uuid":"c","usage":{"output":1}}}
{"type":"usage.record","model":"valid","usage":{"output":1}}
{"event":{"type":"step.end","uuid":"d","usage":{"output":1}}}
{"event":{"type":"step.end","uuid":"e","usage":{"output":1}}}`
	var buf bytes.Buffer
	c := collector{seen: map[string]bool{}, out: json.NewEncoder(&buf)}
	if err := c.scan("kimi", "a", strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(&buf)
	for i, want := range []string{"", "", "", "valid", ""} {
		var r struct{ Model string }
		if err := dec.Decode(&r); err != nil || r.Model != want {
			t.Fatalf("row %d: got %q want %q, err=%v", i, r.Model, want, err)
		}
	}
}

func TestCodexModelContextReset(t *testing.T) {
	const data = `{"type":"turn_context","payload":{"model":"alpha"}}
{"type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":5},"total_token_usage":{"input_tokens":5}}}}
{"type":"event_msg","payload":{"type":"task_started"}}
{"type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":3},"total_token_usage":{"input_tokens":8}}}}`
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	if err := c.scan("codex", "s", strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	r := c.rows[0]
	if r.Models["alpha"].Input != 5 || r.Models["unknown"].Input != 3 || r.Input != 8 {
		t.Fatal(r.Models)
	}
}
