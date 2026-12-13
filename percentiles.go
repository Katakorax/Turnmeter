package main

import (
	"math"
	"sort"
)

func ttftStats(samples []float64) (p50, p95, maximum *float64) {
	if len(samples) == 0 {
		return nil, nil, nil
	}
	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)

	n := len(sorted)
	p50v := sorted[nearestRank(n, 50)-1]
	p95v := sorted[nearestRank(n, 95)-1]
	maxv := sorted[n-1]
	return &p50v, &p95v, &maxv
}

func nearestRank(n, p int) int {
	rank := int(math.Ceil(float64(p) / 100 * float64(n)))
	if rank < 1 {
		return 1
	}
	if rank > n {
		return n
	}
	return rank
}