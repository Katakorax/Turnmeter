package main

import (
	"cmp"
	"slices"
)

func modelNames(r *sessionSummary) []string {
	type entry struct {
		name  string
		calls int64
	}
	var entries []entry
	for name, u := range r.Models {
		clean := cleanID(name)
		if clean == "" {
			continue
		}
		entries = append(entries, entry{clean, u.Calls})
	}
	if len(entries) == 0 {
		if m := cleanID(r.Model); m != "" && m != "mixed" {
			return []string{m}
		}
		return []string{"—"}
	}
	slices.SortFunc(entries, func(a, b entry) int {
		if a.name == "unknown" && b.name != "unknown" {
			return 1
		}
		if b.name == "unknown" && a.name != "unknown" {
			return -1
		}
		if c := cmp.Compare(b.calls, a.calls); c != 0 {
			return c
		}
		return cmp.Compare(a.name, b.name)
	})
	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.name
	}
	return names
}
