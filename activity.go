package main

import (
	"path/filepath"
	"time"
)

type activity struct {
	StartedAt      *time.Time `json:"started_at"`
	LastActivityAt *time.Time `json:"last_activity_at"`
	DurationMS     *int64     `json:"duration_ms"`
	Project        string     `json:"project"`
}

func (a *activity) observe(t time.Time, cwd string) {
	if t.IsZero() {
		return
	}

	if a.StartedAt == nil || t.Before(*a.StartedAt) {
		startedAt := t
		a.StartedAt = &startedAt
	}
	if a.LastActivityAt == nil || t.After(*a.LastActivityAt) {
		lastActivityAt := t
		a.LastActivityAt = &lastActivityAt
	}

	durationMS := a.LastActivityAt.Sub(*a.StartedAt).Milliseconds()
	a.DurationMS = &durationMS

	if a.Project == "" && cwd != "" {
		a.Project = filepath.Base(cwd)
	}
}
