package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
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
	TurnID    string `json:"turn_id,omitempty"`
	Timestamp string `json:"timestamp"`
	Usage
	modelDetails
	TTFT *float64 `json:"ttft_ms"`
}

type Summary struct {
	Count    int   `json:"records"`
	Uncached int64 `json:"uncached_input_tokens"`
	Usage
	TTFTCount int      `json:"ttft_samples"`
	Mean      *float64 `json:"mean_ttft_ms"`
	Hit       *float64 `json:"cache_hit_rate"`
	Skipped   int      `json:"invalid_lines"`
}

func (s *Summary) add(r Record) {
	s.Count++
	s.Uncached += r.Input - r.Read - r.Write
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
	Type, Timestamp             string
	Model, AgentID, UsageScope  string
	Usage                       *kimiUsage
	Time                        int64
	WorkspacePrimaryByWorkspace map[string]string
	Payload                     struct {
		Type, ID, Cwd, Model string
		Info                 *struct {
			Last  *Usage `json:"last_token_usage"`
			Total *Usage `json:"total_token_usage"`
		}
	}
	Event struct {
		Type, UUID, MessageID  string
		LLMFirstTokenLatencyMs *float64
		Usage                  *kimiUsage
	}
}

type sessionKey struct {
	Source  string `json:"source"`
	Session string `json:"session"`
}

type sessionSummary struct {
	sessionKey
	Summary
	activity
	P50     *float64 `json:"p50_ttft_ms"`
	P95     *float64 `json:"p95_ttft_ms"`
	Maximum *float64 `json:"max_ttft_ms"`
	modelDetails
	samples []float64
}

type collector struct {
	periods *periodReport
	groups  map[sessionKey]*sessionSummary
	rows    []*sessionSummary
	seen    map[string]bool
	summary Summary
	out     *json.Encoder
}

func (c *collector) group(src, session string) *sessionSummary {
	if src == "kimi" {
		session, _, _ = strings.Cut(session, "/")
	}
	key := sessionKey{src, session}
	if s := c.groups[key]; s != nil {
		return s
	}
	row := &sessionSummary{sessionKey: key}
	c.rows = append(c.rows, row)
	c.groups[key] = row
	return row
}

func (c *collector) finish() {
	c.rows = slices.DeleteFunc(c.rows, func(r *sessionSummary) bool { return r.Count == 0 && r.Skipped == 0 })
	for _, r := range c.rows {
		r.P50, r.P95, r.Maximum = ttftStats(r.samples)
		r.samples = nil
	}
}

// Ignore background snapshots and repeated token notifications. Accepted usage
// records contribute their timestamp only after deduplication.
func (c *collector) observe(src, session string, l *line) {
	if src == "codex" {
		p := l.Payload
		switch l.Type {
		case "session_meta", "turn_context":
		case "response_item":
			if p.Type != "message" && p.Type != "function_call" && p.Type != "function_call_output" {
				return
			}
		case "event_msg":
			switch p.Type {
			case "task_started", "task_complete", "user_message", "agent_message", "turn_aborted":
			default:
				return
			}
		default:
			return
		}
		t, _ := time.Parse(time.RFC3339Nano, l.Timestamp)
		c.group(src, session).observe(t, p.Cwd)
		return
	}
	if len(l.WorkspacePrimaryByWorkspace) > 0 {
		keys := slices.Sorted(maps.Keys(l.WorkspacePrimaryByWorkspace))
		row := c.group(src, session)
		if row.Project == "" {
			for _, key := range keys {
				if cwd := l.WorkspacePrimaryByWorkspace[key]; cwd != "" {
					row.Project = filepath.Base(cwd)
					break
				}
			}
		}
	}
	if l.Time > 0 && (l.Type == "turn.prompt" || l.Type == "turn.ended" || l.Event.Type == "step.begin" || l.Event.Type == "content.part" || l.Event.Type == "tool.result") {
		c.group(src, session).observe(time.UnixMilli(l.Time).UTC(), "")
	}
}

func (c *collector) skip(src, session string) {
	c.summary.Skipped++
	if c.groups != nil {
		c.group(src, session).Skipped++
	}
}

func (c *collector) scan(src, session string, f io.Reader) error {
	var models modelContext
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, 128<<20)
	for scanner.Scan() {
		var l line
		if json.Unmarshal(scanner.Bytes(), &l) != nil {
			models = modelContext{}
			c.skip(src, session)
			continue
		}
		if src == "codex" && l.Type == "session_meta" && l.Payload.ID != "" {
			session = l.Payload.ID
		}
		if c.groups != nil {
			c.observe(src, session, &l)
		}
		model := models.observe(src, &l)
		var key string
		r := Record{Source: src, Session: session, Timestamp: l.Timestamp}
		if src == "codex" {
			p := l.Payload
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
			if l.Time > 0 {
				r.Timestamp = time.UnixMilli(l.Time).UTC().Format(time.RFC3339Nano)
			}
		}
		r.Model = model
		if err := c.record(r, key); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (c *collector) record(r Record, key string) error {
	src, session := r.Source, r.Session
	if r.Input < 0 || r.Read < 0 || r.Write < 0 || r.Output < 0 || r.Read+r.Write > r.Input {
		c.skip(src, session)
		return nil
	}
	id := src + "\x00" + session + "\x00" + key
	if c.seen[id] {
		return nil
	}
	c.seen[id] = true
	c.summary.add(r)
	t, _ := time.Parse(time.RFC3339Nano, r.Timestamp)
	if c.periods != nil {
		c.periods.add(r, t, src == "grok" && key == "snapshot")
	}
	if c.groups != nil {
		row := c.group(src, session)
		row.add(r)
		if src == "grok" {
			row.modelDetails.merge(r.modelDetails)
		} else {
			row.addModelSample(r)
		}
		row.observe(t, "")
		if r.TTFT != nil {
			row.samples = append(row.samples, *r.TTFT)
		}
	}
	if c.out != nil {
		if err := c.out.Encode(r); err != nil {
			return err
		}
	}
	return nil
}

// Older Kimi wire logs may omit workspace snapshots. The state file is
// optional and can be mid-write while the client is running.
func kimiProject(dir string) string {
	path := filepath.Join(dir, "state.json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	var metadata struct{ Cwd string }
	if json.NewDecoder(io.LimitReader(f, 8<<20)).Decode(&metadata) != nil || metadata.Cwd == "" {
		return ""
	}
	return filepath.Base(metadata.Cwd)
}

func (c *collector) walk(src, root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if src == "grok" {
			if d.Type().IsRegular() && d.Name() == "usage.json" {
				return c.readGrok(path)
			}
			return nil
		}
		if src == "claude" {
			if d.Type().IsRegular() && strings.HasSuffix(path, ".jsonl") {
				return c.readClaude(path, strings.TrimSuffix(d.Name(), ".jsonl"))
			}
			return nil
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
				rootDir := filepath.Dir(parent)
				session = filepath.Base(rootDir) + "/" + session
				if c.groups != nil && strings.HasPrefix(filepath.Base(rootDir), "session_") {
					row := c.group(src, session)
					if row.Project == "" {
						row.Project = kimiProject(rootDir)
					}
				}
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
