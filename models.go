package main

type modelUsage struct {
	Usage
	Calls int64 `json:"model_calls"`
}

type modelDetails struct {
	Model      string                `json:"model,omitempty"`
	TurnCount  int64                 `json:"turn_count,omitempty"`
	ModelCalls int64                 `json:"model_calls,omitempty"`
	Models     map[string]modelUsage `json:"model_usage,omitempty"`
}

func (d *modelDetails) merge(other modelDetails) {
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

type kimiUsage struct {
	InputOther, InputCacheRead, InputCacheCreation, Output int64
}

// A context belongs to one file. Never reuse an agent's model across scans.
type modelContext struct {
	codex     string
	pending   *line
	ambiguous bool
}

func (m *modelContext) observe(src string, l *line) string {
	if src == "codex" {
		switch {
		case l.Type == "session_meta", l.Type == "event_msg" && l.Payload.Type == "task_started":
			m.codex = ""
		case l.Type == "turn_context":
			m.codex = l.Payload.Model
		}
		return m.codex
	}
	// usage.record labels a step; only step.end contributes tokens and TTFT.
	switch {
	case l.Type == "turn.prompt", l.Type == "turn.ended", l.Event.Type == "step.begin":
		m.pending = nil
		m.ambiguous = false
	case l.Type == "usage.record" && (l.UsageScope == "" || l.UsageScope == "turn"):
		m.ambiguous = m.pending != nil
		m.pending = l
	case l.Event.Type == "step.end":
		p, ambiguous := m.pending, m.ambiguous
		m.pending = nil
		m.ambiguous = false
		if !ambiguous && p != nil && p.AgentID == l.AgentID && p.Usage != nil && l.Event.Usage != nil && *p.Usage == *l.Event.Usage {
			return p.Model
		}
	}
	return ""
}

func (row *sessionSummary) addModelSample(r Record) {
	name := r.Model
	if name == "" {
		name = "unknown"
	}
	row.modelDetails.merge(modelDetails{
		Model: name, ModelCalls: 1,
		Models: map[string]modelUsage{name: {Usage: r.Usage, Calls: 1}},
	})
}
