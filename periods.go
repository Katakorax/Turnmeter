package main

import (
	"strings"
	"time"
)

// Calendar boundaries use the snapshot's timezone, including across DST.
func periodStarts(now time.Time) [3]time.Time {
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	return [3]time.Time{today.AddDate(0, 0, 1-d), today.AddDate(0, 0, -6), today.AddDate(0, 0, -29)}
}

type periodTotal struct {
	Summary
	sessions map[sessionKey]struct{}
}

type periodReport struct {
	now      time.Time
	starts   [3]time.Time
	totals   map[string][]periodTotal
	excluded map[string]int
}

func newPeriodReport(now time.Time) *periodReport {
	p := &periodReport{now: now, starts: periodStarts(now), totals: make(map[string][]periodTotal), excluded: make(map[string]int)}
	for _, src := range sources {
		p.totals[src] = make([]periodTotal, len(p.starts))
		for i := range p.starts {
			p.totals[src][i].sessions = make(map[sessionKey]struct{})
		}
	}
	return p
}

// Only dated, deduplicated usage contributes. A Grok snapshot covering a
// whole session cannot safely be assigned to its last update date.
func (p *periodReport) add(r Record, t time.Time, snapshot bool) {
	if snapshot || t.IsZero() || t.After(p.now) {
		p.excluded[""]++
		p.excluded[r.Source]++
		return
	}
	session := r.Session
	if r.Source == "kimi" {
		session, _, _ = strings.Cut(session, "/")
	}
	key := sessionKey{r.Source, session}
	for i, start := range p.starts {
		if t.Before(start) {
			continue
		}
		for _, source := range []string{"", r.Source} {
			total := &p.totals[source][i]
			total.add(r)
			total.sessions[key] = struct{}{}
		}
	}
}
