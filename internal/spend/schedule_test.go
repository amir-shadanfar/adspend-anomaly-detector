package spend

import (
	"testing"
	"time"
)

func TestScheduleDays(t *testing.T) {
	june := func(day, hour int) time.Time {
		return time.Date(2026, time.June, day, hour, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name     string
		schedule Schedule
		want     int
		wantOK   bool
	}{
		{name: "ten days", schedule: Schedule{Start: june(1, 0), End: june(10, 0)}, want: 10, wantOK: true},
		{name: "single day", schedule: Schedule{Start: june(1, 0), End: june(1, 0)}, want: 1, wantOK: true},
		{name: "time of day is ignored", schedule: Schedule{Start: june(1, 23), End: june(2, 1)}, want: 2, wantOK: true},
		{name: "no end date", schedule: Schedule{Start: june(1, 0)}},
		{name: "no start date", schedule: Schedule{End: june(10, 0)}},
		{name: "end before start", schedule: Schedule{Start: june(10, 0), End: june(1, 0)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.schedule.Days()
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Days() = %d, %t, want %d, %t", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestScheduleWithin(t *testing.T) {
	day := func(month time.Month, day int) time.Time {
		return time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)
	}
	campaign := Schedule{Start: day(time.June, 1), End: day(time.August, 31)}
	openEnded := Schedule{Start: day(time.June, 1)}

	tests := []struct {
		name  string
		inner Schedule
		outer Schedule
		want  bool
	}{
		{name: "inside", inner: Schedule{Start: day(time.June, 15), End: day(time.July, 15)}, outer: campaign, want: true},
		{name: "same dates", inner: campaign, outer: campaign, want: true},
		{name: "ends one day too late", inner: Schedule{Start: day(time.June, 1), End: day(time.September, 1)}, outer: campaign},
		{name: "starts one day too early", inner: Schedule{Start: day(time.May, 31), End: day(time.July, 1)}, outer: campaign},
		{name: "starts before and ends after", inner: Schedule{Start: day(time.May, 1), End: day(time.September, 30)}, outer: campaign},
		{name: "no end inside an ending parent", inner: Schedule{Start: day(time.June, 15)}, outer: campaign},
		{name: "any end inside an open-ended parent", inner: Schedule{Start: day(time.June, 15), End: day(time.December, 31)}, outer: openEnded, want: true},
		{name: "no end inside an open-ended parent", inner: Schedule{Start: day(time.June, 15)}, outer: openEnded, want: true},
		{name: "no start date", inner: Schedule{End: day(time.July, 1)}, outer: campaign},
		{name: "parent without a start date", inner: campaign, outer: Schedule{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.inner.Within(tt.outer); got != tt.want {
				t.Errorf("Within() = %t, want %t", got, tt.want)
			}
		})
	}
}
