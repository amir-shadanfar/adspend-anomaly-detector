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
