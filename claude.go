package main

import (
	"bufio"
	"encoding/json"
	"os"
	"time"
)

// Claude Code repeats one API response on each content-block line. Only usage
// fields are decoded; message text is never retained.
type claudeLine struct {
	Type, Timestamp, SessionID, UUID, RequestID, Cwd string
	Message                                          *struct {
		ID, Model string
		Usage     *struct {
			InputTokens              int64 `json:"input_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			OutputTokensDetails      *struct {
				ThinkingTokens *int64 `json:"thinking_tokens"`
			} `json:"output_tokens_details"`
		} `json:"usage"`
	} `json:"message"`
}

func (c *collector) readClaude(path, fileSession string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 128<<20)
	session := fileSession
	for scanner.Scan() {
		var l claudeLine
		if json.Unmarshal(scanner.Bytes(), &l) != nil {
			c.skip("claude", session)
			continue
		}
		if l.SessionID != "" {
			session = l.SessionID
		}
		if c.groups != nil && (l.Type == "user" || l.Type == "assistant") {
			t, _ := time.Parse(time.RFC3339Nano, l.Timestamp)
			c.group("claude", session).observe(t, l.Cwd)
		}
		msg := l.Message
		if l.Type != "assistant" || msg == nil || msg.Usage == nil || msg.Model == "<synthetic>" {
			continue
		}
		u := msg.Usage
		var reasoning int64
		if u.OutputTokensDetails != nil && u.OutputTokensDetails.ThinkingTokens != nil {
			reasoning = *u.OutputTokensDetails.ThinkingTokens
		}
		r := Record{
			Source: "claude", Session: session, Timestamp: l.Timestamp,
			Usage: Usage{
				Input: u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens,
				Read:  u.CacheReadInputTokens, Write: u.CacheCreationInputTokens,
				Output: u.OutputTokens, Reasoning: reasoning,
			},
		}
		r.Model = msg.Model
		if r.Input == 0 && r.Read == 0 && r.Write == 0 && r.Output == 0 && r.Reasoning == 0 {
			continue
		}
		req := l.RequestID
		if req == "" {
			req = l.UUID
		}
		if msg.ID == "" && req == "" {
			c.skip("claude", session)
			continue
		}
		if err := c.record(r, msg.ID+"\x00"+req); err != nil {
			return err
		}
	}
	return scanner.Err()
}
