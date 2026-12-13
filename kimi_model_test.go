package main

import (
	"strings"
	"testing"
)

func TestKimiModelAttribution(t *testing.T) {
	const data = `{"time":1000,"event":{"type":"step.begin","uuid":"begin-1"}}
{"time":1001,"type":"usage.record","model":"kimi-k2","usage":{"inputOther":10,"inputCacheRead":6,"inputCacheCreation":2,"output":3}}
{"time":1002,"event":{"type":"step.end","uuid":"end-1","llmFirstTokenLatencyMs":100,"usage":{"inputOther":10,"inputCacheRead":6,"inputCacheCreation":2,"output":3}}}
{"time":2000,"event":{"type":"step.begin","uuid":"begin-2"}}
{"time":2001,"type":"usage.record","model":"unmatched-model","usage":{"inputOther":99,"inputCacheRead":6,"inputCacheCreation":2,"output":3}}
{"time":2002,"event":{"type":"step.end","uuid":"end-2","llmFirstTokenLatencyMs":200,"usage":{"inputOther":20,"inputCacheRead":5,"inputCacheCreation":1,"output":4}}}
`
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	if err := c.scan("kimi", "session", strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	c.finish()

	wantUsage := Usage{Input: 44, Read: 11, Write: 3, Output: 7}
	if c.summary.Count != 2 || c.summary.Usage != wantUsage || c.summary.Uncached != 30 || c.summary.Skipped != 0 {
		t.Fatalf("overall summary changed: %+v", c.summary)
	}
	if c.summary.TTFTCount != 2 || c.summary.Mean == nil || *c.summary.Mean != 150 {
		t.Fatalf("overall TTFT changed: %+v", c.summary)
	}
	if len(c.rows) != 1 {
		t.Fatalf("sessions = %d, want 1", len(c.rows))
	}
	row := c.rows[0]
	if row.Count != 2 || row.Usage != wantUsage || row.TTFTCount != 2 || row.Mean == nil || *row.Mean != 150 {
		t.Fatalf("session summary changed: %+v", row.Summary)
	}
	if _, ok := row.Models["unmatched-model"]; ok {
		t.Fatalf("mismatched usage was assigned to its declared model: %+v", row.Models)
	}
	model := row.Models["kimi-k2"]
	if model.Input != 18 || model.Output != 3 || model.Calls != 1 {
		t.Fatalf("kimi-k2 usage = %+v, want input 18, output 3, calls 1", model)
	}
}
