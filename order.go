package main

import (
	"cmp"
	"slices"
	"time"
)

var orders = []string{"最近活跃", "开始时间", "会话跨度", "记录数", "输入", "输出", "未缓存输入", "缓存命中率", "平均 TTFT"}

func optional[T any](a, b *T, compare func(T, T) int, asc bool) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return 1
	}
	if b == nil {
		return -1
	}
	if asc {
		return compare(*a, *b)
	}
	return compare(*b, *a)
}

func (m *menu) reorder() {
	slices.SortStableFunc(m.rows, func(a, b *sessionSummary) int {
		var result int
		switch m.order {
		case 0:
			return optional(a.LastActivityAt, b.LastActivityAt, time.Time.Compare, m.asc)
		case 1:
			return optional(a.StartedAt, b.StartedAt, time.Time.Compare, m.asc)
		case 2:
			return optional(a.DurationMS, b.DurationMS, cmp.Compare[int64], m.asc)
		case 3:
			result = cmp.Compare(a.Count, b.Count)
		case 4:
			result = cmp.Compare(a.Input, b.Input)
		case 5:
			result = cmp.Compare(a.Output, b.Output)
		case 6:
			result = cmp.Compare(a.Uncached, b.Uncached)
		case 7:
			return optional(a.Hit, b.Hit, cmp.Compare[float64], m.asc)
		case 8:
			return optional(a.Mean, b.Mean, cmp.Compare[float64], m.asc)
		}
		if m.asc {
			return result
		}
		return -result
	})
	m.pos = 0
}
