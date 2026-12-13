package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestActivityObserveAggregatesOutOfOrderTimes(t *testing.T) {
	var a activity
	base := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)

	a.observe(base.Add(5*time.Second), "/work/usage-record")
	a.observe(base.Add(10*time.Second), "")
	a.observe(base, "/work/other-project")

	assertTime(t, "StartedAt", a.StartedAt, base)
	assertTime(t, "LastActivityAt", a.LastActivityAt, base.Add(10*time.Second))
	if a.DurationMS == nil || *a.DurationMS != 10000 {
		t.Fatalf("DurationMS = %v, want 10000", a.DurationMS)
	}
	if a.Project != "usage-record" {
		t.Fatalf("Project = %q, want %q", a.Project, "usage-record")
	}
}

func TestActivityObserveIgnoresZeroTime(t *testing.T) {
	var a activity

	a.observe(time.Time{}, "/work/usage-record")

	if a.StartedAt != nil || a.LastActivityAt != nil || a.DurationMS != nil || a.Project != "" {
		t.Fatalf("zero time changed activity: %+v", a)
	}
}

func TestActivityObserveUsesFirstNonemptyWorkingDirectory(t *testing.T) {
	var a activity
	now := time.Now()

	a.observe(now, "")
	a.observe(now, "/work/first-project")
	a.observe(now, "/work/second-project")

	if a.Project != "first-project" {
		t.Fatalf("Project = %q, want %q", a.Project, "first-project")
	}
}

func TestActivityJSONFieldNames(t *testing.T) {
	now := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	durationMS := int64(1500)
	a := activity{
		StartedAt:      &now,
		LastActivityAt: &now,
		DurationMS:     &durationMS,
		Project:        "usage-record",
	}

	got, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"started_at":"2026-12-13T12:00:00Z","last_activity_at":"2026-12-13T12:00:00Z","duration_ms":1500,"project":"usage-record"}`
	if string(got) != want {
		t.Fatalf("JSON = %s, want %s", got, want)
	}
}

func assertTime(t *testing.T, name string, got *time.Time, want time.Time) {
	t.Helper()
	if got == nil || !got.Equal(want) {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
}
