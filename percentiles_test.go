package main

import (
	"reflect"
	"testing"
)

func TestTtftStatsEmpty(t *testing.T) {
	p50, p95, max := ttftStats(nil)
	if p50 != nil || p95 != nil || max != nil {
		t.Fatalf("empty: p50=%v p95=%v max=%v", p50, p95, max)
	}
	p50, p95, max = ttftStats([]float64{})
	if p50 != nil || p95 != nil || max != nil {
		t.Fatalf("zero length: p50=%v p95=%v max=%v", p50, p95, max)
	}
}

func TestTtftStatsTwentySamples(t *testing.T) {
	samples := make([]float64, 20)
	for i := range samples {
		samples[i] = float64(i + 1)
	}
	backup := append([]float64(nil), samples...)

	p50, p95, max := ttftStats(samples)
	if !reflect.DeepEqual(samples, backup) {
		t.Fatal("input mutated")
	}
	if p50 == nil || p95 == nil || max == nil {
		t.Fatal("expected non-nil stats")
	}
	if *p50 != 10 || *p95 != 19 || *max != 20 {
		t.Fatalf("got p50=%v p95=%v max=%v", *p50, *p95, *max)
	}
}

func TestTtftStatsUnsorted(t *testing.T) {
	samples := []float64{100, 1, 50, 25, 75}
	p50, _, max := ttftStats(samples)
	if p50 == nil || max == nil {
		t.Fatal("expected non-nil")
	}
	if *p50 != 50 || *max != 100 {
		t.Fatalf("got p50=%v max=%v", *p50, *max)
	}
	if samples[0] != 100 {
		t.Fatal("input mutated")
	}
}