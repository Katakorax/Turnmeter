package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type modelUsage struct {
	Usage
	Calls int64 `json:"model_calls"`
}

type grokDetails struct {
	Model      string                `json:"model,omitempty"`
	TurnCount  int64                 `json:"turn_count,omitempty"`
	ModelCalls int64                 `json:"model_calls,omitempty"`
	Models     map[string]modelUsage `json:"model_usage,omitempty"`
}

func (d *grokDetails) merge(other grokDetails) {
	d.TurnCount += other.TurnCount
	d.ModelCalls += other.ModelCalls
	if d.Model == "" {
		d.Model = other.Model
	} else if other.Model != "" && other.Model != d.Model {
		d.Model = "mixed"
	}
	for name, v := range other.Models {
		if d.Models == nil {
			d.Models = make(map[string]modelUsage)
		}
		m := d.Models[name]
		m.Input += v.Input
		m.Output += v.Output
		m.Read += v.Read
		m.Write += v.Write
		m.Reasoning += v.Reasoning
		m.Calls += v.Calls
		d.Models[name] = m
	}
}

type grokCounts struct {
	InputTokens, OutputTokens, CachedReadTokens, CacheCreationTokens, ReasoningTokens, ModelCalls int64
}

func (g grokCounts) usage() Usage {
	return Usage{Input: g.InputTokens, Output: g.OutputTokens, Read: g.CachedReadTokens, Write: g.CacheCreationTokens, Reasoning: g.ReasoningTokens}
}

type grokTurn struct {
	grokCounts
	TurnID, EndedAt, PrimaryModelID string
	TurnNumber, TurnCount           int64
	ModelUsage                      map[string]grokCounts
}

func (c *collector) readGrok(path string) error {
	var data struct {
		SessionID, UpdatedAt string
		Session              *grokTurn
		Turns                []grokTurn
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if json.Unmarshal(raw, &data) != nil || data.SessionID == "" {
		c.skip("grok", filepath.Base(dir))
		return nil
	}
	// The session total and per-model counts describe the same tokens as turns.
	// Use a session snapshot only when there is no turn breakdown.
	fallback := len(data.Turns) == 0
	if fallback {
		if data.Session == nil || (data.Session.ModelCalls == 0 && data.Session.InputTokens == 0 && data.Session.OutputTokens == 0) {
			return nil
		}
		data.Session.EndedAt = data.UpdatedAt
		data.Turns = []grokTurn{*data.Session}
	}
	if c.groups != nil {
		t, cwd := grokMeta(dir)
		row := c.group("grok", data.SessionID)
		row.observe(t, cwd)
		if row.Project == "" && cwd != "" {
			row.Project = filepath.Base(cwd)
		}
	}
	for _, turn := range data.Turns {
		key := "id:" + turn.TurnID
		if fallback {
			key = "snapshot"
		} else if turn.TurnID == "" {
			if turn.TurnNumber <= 0 {
				c.skip("grok", data.SessionID)
				continue
			}
			key = "turn:" + strconv.FormatInt(turn.TurnNumber, 10)
		}
		r := Record{Source: "grok", Session: data.SessionID, Usage: turn.usage()}
		if t, err := time.Parse(time.RFC3339Nano, turn.EndedAt); err == nil {
			r.Timestamp = t.UTC().Format(time.RFC3339Nano)
		}
		r.TurnID = turn.TurnID
		r.Model = turn.PrimaryModelID
		r.ModelCalls = turn.ModelCalls
		r.TurnCount = turn.TurnCount
		if !fallback {
			r.TurnCount = 1
		}
		if len(turn.ModelUsage) > 0 {
			r.Models = make(map[string]modelUsage)
			for name, g := range turn.ModelUsage {
				r.Models[name] = modelUsage{Usage: g.usage(), Calls: g.ModelCalls}
			}
		}
		if err := c.record(r, key); err != nil {
			return err
		}
	}
	return nil
}
