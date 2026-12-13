package main

import (
	"reflect"
	"testing"
)

func TestModelNamesFromModels(t *testing.T) {
	r := &sessionSummary{
		modelDetails: modelDetails{
			Model: "mixed",
			Models: map[string]modelUsage{
				"model-b": {Calls: 3},
				"model-a": {Calls: 5},
				"unknown": {Calls: 9},
			},
		},
	}
	got := modelNames(r)
	want := []string{"model-a", "model-b", "unknown"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestModelNamesTieBreakAlphabetical(t *testing.T) {
	r := &sessionSummary{
		modelDetails: modelDetails{
			Models: map[string]modelUsage{
				"zeta":  {Calls: 2},
				"alpha": {Calls: 2},
			},
		},
	}
	got := modelNames(r)
	want := []string{"alpha", "zeta"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestModelNamesFallbackPrimary(t *testing.T) {
	r := &sessionSummary{modelDetails: modelDetails{Model: "gpt-5"}}
	got := modelNames(r)
	if !reflect.DeepEqual(got, []string{"gpt-5"}) {
		t.Fatalf("got %v", got)
	}
}

func TestModelNamesMixedOrEmpty(t *testing.T) {
	for _, model := range []string{"", "mixed"} {
		r := &sessionSummary{modelDetails: modelDetails{Model: model}}
		got := modelNames(r)
		if !reflect.DeepEqual(got, []string{"—"}) {
			t.Fatalf("model %q: got %v", model, got)
		}
	}
}

func TestModelNamesSanitizeAndSkipBlank(t *testing.T) {
	r := &sessionSummary{
		modelDetails: modelDetails{
			Models: map[string]modelUsage{
				"ok-model": {Calls: 1},
				"\x00":     {Calls: 99},
			},
		},
	}
	got := modelNames(r)
	if !reflect.DeepEqual(got, []string{"ok-model"}) {
		t.Fatalf("got %v", got)
	}
}
