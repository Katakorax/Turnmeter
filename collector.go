package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Usage struct {
	Input     int64 `json:"input_tokens"`
	Read      int64 `json:"cached_input_tokens"`
	Write     int64 `json:"cache_write_input_tokens"`
	Output    int64 `json:"output_tokens"`
	Reasoning int64 `json:"reasoning_output_tokens"`
}

type Record struct {
	Source    string `json:"source"`
	Session   string `json:"session"`
	Timestamp string `json:"timestamp"`
	Usage
	TTFT *float64 `json:"ttft_ms"`
}

type Summary struct {
	Count int `json:"records"`
	Usage
	TTFTCount int      `json:"ttft_samples"`
	Mean      *float64 `json:"mean_ttft_ms"`
	Hit       *float64 `json:"cache_hit_rate"`
	Skipped   int      `json:"invalid_lines"`
}

func (s *Summary) add(r Record) {
	s.Count++
	s.Input += r.Input
	s.Read += r.Read
	s.Write += r.Write
	s.Output += r.Output
	s.Reasoning += r.Reasoning
	if s.Input > 0 {
		v := float64(s.Read) / float64(s.Input)
		s.Hit = &v
	}
	if r.TTFT != nil {
		if s.Mean == nil {
			s.Mean = new(float64)
		}
		s.TTFTCount++
		*s.Mean += (*r.TTFT - *s.Mean) / float64(s.TTFTCount)
	}
}

type line struct {
	Type, Timestamp string
	Time            int64
	Payload         struct {
		Type, ID string
		Info     *struct {
			Last  *Usage `json:"last_token_usage"`
			Total *Usage `json:"total_token_usage"`
		}
	}
	Event struct {
		Type, UUID, MessageID  string
		LLMFirstTokenLatencyMs *float64
		Usage                  *struct{ InputOther, InputCacheRead, InputCacheCreation, Output int64 }
	}
}

type sessionKey struct {
	Source  string `json:"source"`
	Session string `json:"session"`
}

type sessionSummary struct {
	sessionKey
	Summary
}

type collector struct {
	groups  map[sessionKey]*Summary
	rows    []*sessionSummary
	seen    map[string]bool
	summary Summary
	out     *json.Encoder
}

func (c *collector) group(src, session string) *Summary {
	if src == "kimi" {
		session, _, _ = strings.Cut(session, "/")
	}
	key := sessionKey{src, session}
	if s := c.groups[key]; s != nil {
		return s
	}
	row := &sessionSummary{sessionKey: key}
	c.rows = append(c.rows, row)
	c.groups[key] = &row.Summary
	return &row.Summary
}

func (c *collector) skip(src, session string) {
	c.summary.Skipped++
	if c.groups != nil {
		c.group(src, session).Skipped++
	}
}

func (c *collector) scan(src, session string, f io.Reader) error {
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 128<<20)
	for scanner.Scan() {
		var l line
		if json.Unmarshal(scanner.Bytes(), &l) != nil {
			c.skip(src, session)
			continue
		}
		var key string
		r := Record{Source: src, Session: session, Timestamp: l.Timestamp}
		if src == "codex" {
			p := l.Payload
			if l.Type == "session_meta" && p.ID != "" {
				session = p.ID
				continue
			}
			if l.Type != "event_msg" || p.Type != "token_count" || p.Info == nil {
				continue
			}
			// Repeated rate-limit notifications can carry the same usage snapshot.
			if p.Info.Last == nil || p.Info.Total == nil {
				c.skip(src, session)
				continue
			}
			r.Usage = *p.Info.Last
			key = fmt.Sprint(*p.Info.Total)
		} else {
			e := l.Event
			if e.Type != "step.end" || e.Usage == nil {
				continue
			}
			key = e.MessageID
			if key == "" {
				key = e.UUID
			}
			if key == "" {
				c.skip(src, session)
				continue
			}
			u := e.Usage
			r.Input = u.InputOther + u.InputCacheRead + u.InputCacheCreation
			r.Read = u.InputCacheRead
			r.Write = u.InputCacheCreation
			r.Output = u.Output
			r.TTFT = e.LLMFirstTokenLatencyMs
			if r.TTFT != nil && *r.TTFT < 0 {
				r.TTFT = nil
			}
			r.Timestamp = time.UnixMilli(l.Time).UTC().Format(time.RFC3339Nano)
		}
		if r.Input < 0 || r.Read < 0 || r.Write < 0 || r.Output < 0 || r.Read+r.Write > r.Input {
			c.skip(src, session)
			continue
		}
		id := src + "\x00" + session + "\x00" + key
		if c.seen[id] {
			continue
		}
		c.seen[id] = true
		c.summary.add(r)
		if c.groups != nil {
			c.group(src, session).add(r)
		}
		if c.out != nil {
			if err := c.out.Encode(r); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

func (c *collector) walk(src, root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		session := strings.TrimSuffix(d.Name(), ".jsonl")
		if src == "kimi" {
			if d.Name() != "wire.jsonl" {
				return nil
			}
			dir := filepath.Dir(path)
			session = filepath.Base(dir)
			parent := filepath.Dir(dir)
			if filepath.Base(parent) == "agents" {
				session = filepath.Base(filepath.Dir(parent)) + "/" + session
			}
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		return c.scan(src, session, f)
	})
}
