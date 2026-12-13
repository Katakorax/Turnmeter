package main

import (
	"testing"
	"time"
)

func midnight(loc *time.Location, y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

func TestPeriodStarts(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		now  time.Time
		want [3]time.Time
	}{
		{
			name: "ordinary midsummer local afternoon",
			now:  time.Date(2026, 7, 15, 14, 30, 0, 0, loc),
			want: [3]time.Time{
				midnight(loc, 2026, time.July, 1),
				midnight(loc, 2026, time.July, 9),
				midnight(loc, 2026, time.June, 16),
			},
		},
		{
			name: "UTC+8 just after local midnight",
			now:  time.Date(2026, 3, 1, 0, 0, 30, 0, loc),
			want: [3]time.Time{
				midnight(loc, 2026, time.March, 1),
				midnight(loc, 2026, time.February, 23),
				midnight(loc, 2026, time.January, 31),
			},
		},
		{
			name: "year rollover week and month span prior year",
			now:  time.Date(2026, 1, 5, 10, 0, 0, 0, loc),
			want: [3]time.Time{
				midnight(loc, 2026, time.January, 1),
				midnight(loc, 2025, time.December, 30),
				midnight(loc, 2025, time.December, 7),
			},
		},
		{
			name: "leap day February 29",
			now:  time.Date(2024, 2, 29, 12, 0, 0, 0, loc),
			want: [3]time.Time{
				midnight(loc, 2024, time.February, 1),
				midnight(loc, 2024, time.February, 23),
				midnight(loc, 2024, time.January, 31),
			},
		},
		{
			name: "UTC instant is next calendar day in UTC+8",
			now:  time.Date(2026, 6, 15, 20, 0, 0, 0, time.UTC).In(loc),
			want: [3]time.Time{
				midnight(loc, 2026, time.June, 1),
				midnight(loc, 2026, time.June, 10),
				midnight(loc, 2026, time.May, 18),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := periodStarts(tc.now)
			for i, label := range []string{"MTD", "week", "month"} {
				if !got[i].Equal(tc.want[i]) {
					t.Fatalf("%s: got %s want %s", label, got[i], tc.want[i])
				}
				if got[i].Location().String() != tc.now.Location().String() {
					t.Fatalf("%s: location %s want %s", label, got[i].Location(), tc.now.Location())
				}
				h, m, s := got[i].Clock()
				if h != 0 || m != 0 || s != 0 {
					t.Fatalf("%s: not midnight: %v", label, got[i])
				}
			}
		})
	}
}
