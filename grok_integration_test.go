package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGrokIntegration(t *testing.T) {
	dir := t.TempDir()
	const fixture = `{
  "sessionId": "grok-session-1",
  "session": {
      "inputTokens": 100,
      "outputTokens": 15,
      "cachedReadTokens": 60,
      "cacheCreationTokens": 10,
      "reasoningTokens": 5,
      "modelCalls": 3,
      "turnCount": 2
    },
    "turns": [
      {
        "turnId": "turn-1",
        "primaryModelId":"demo",
        "modelUsage":{"demo":{"inputTokens":60,"modelCalls":2}},
        "endedAt": "2026-12-13T10:00:00Z",
        "inputTokens": 60,
        "outputTokens": 10,
        "cachedReadTokens": 40,
        "cacheCreationTokens": 6,
        "reasoningTokens": 3,
        "modelCalls": 2,
        "turnCount": 1
      },
      {
        "turnId": "turn-2",
        "primaryModelId":"demo",
        "modelUsage":{"demo":{"inputTokens":40,"modelCalls":1}},
        "endedAt": "2026-12-13T10:01:00Z",
        "inputTokens": 40,
        "outputTokens": 5,
        "cachedReadTokens": 20,
        "cacheCreationTokens": 4,
        "reasoningTokens": 2,
        "modelCalls": 1,
        "turnCount": 1
      }
    ]
}`
	if err := os.WriteFile(filepath.Join(dir, "usage.json"), []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}

	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	if err := c.walk("grok", dir); err != nil {
		t.Fatal(err)
	}
	if err := c.walk("grok", dir); err != nil {
		t.Fatal(err)
	}
	c.finish()

	wantUsage := Usage{Input: 100, Read: 60, Write: 10, Output: 15, Reasoning: 5}
	if c.summary.Count != 2 || c.summary.Usage != wantUsage || c.summary.Uncached != 30 {
		t.Fatalf("summary = %+v, want 2 records, usage %+v, and 30 uncached input tokens", c.summary, wantUsage)
	}
	if c.summary.TTFTCount != 0 || c.summary.Mean != nil {
		t.Fatalf("summary has unexpected TTFT data: %+v", c.summary)
	}
	if c.summary.Skipped != 0 {
		t.Fatalf("invalid lines = %d, want 0", c.summary.Skipped)
	}
	if c.summary.Hit == nil || *c.summary.Hit != 0.6 {
		t.Fatalf("cache hit rate = %v, want 0.6", c.summary.Hit)
	}

	if len(c.rows) != 1 {
		t.Fatalf("sessions = %d, want 1", len(c.rows))
	}
	row := c.rows[0]
	if row.TurnCount != 2 || row.ModelCalls != 3 || row.Model != "demo" || row.Models["demo"].Input != 100 || row.Models["demo"].Calls != 3 {
		t.Fatal(row.modelDetails)
	}
	if row.Source != "grok" || row.Session != "grok-session-1" {
		t.Fatalf("session key = %+v, want grok/grok-session-1", row.sessionKey)
	}
	if row.Count != 2 || row.Usage != wantUsage || row.Uncached != 30 {
		t.Fatalf("session summary = %+v, want totals without double counting", row.Summary)
	}
	if row.TTFTCount != 0 || row.Mean != nil || row.P50 != nil || row.P95 != nil || row.Maximum != nil {
		t.Fatalf("session has unexpected TTFT data: %+v", row)
	}
}

func TestGrokSnapshotOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	if err := os.WriteFile(path, []byte(`{"sessionId":"s","updatedAt":"2026-12-13T10:00:00Z","session":{"turnCount":3,"modelCalls":7,"inputTokens":50,"outputTokens":10}}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := collector{seen: map[string]bool{}, groups: map[sessionKey]*sessionSummary{}}
	if err := c.walk("grok", path); err != nil {
		t.Fatal(err)
	}
	c.finish()
	if len(c.rows) != 1 || c.rows[0].Count != 1 || c.rows[0].TurnCount != 3 || c.rows[0].ModelCalls != 7 || c.rows[0].Input != 50 {
		t.Fatal(c.rows)
	}
}

func TestGrokTurnNumberFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	const fixture = `{"sessionId":"s","turns":[
		{"turnNumber":1,"inputTokens":10},
		{"turnNumber":1,"inputTokens":10},
		{"turnNumber":2,"inputTokens":20},
		{"inputTokens":30}
	]}`
	if err := os.WriteFile(path, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	c := collector{seen: map[string]bool{}}
	if err := c.walk("grok", path); err != nil {
		t.Fatal(err)
	}
	if c.summary.Count != 2 || c.summary.Input != 30 || c.summary.Skipped != 1 {
		t.Fatalf("unexpected summary: %+v", c.summary)
	}
}
