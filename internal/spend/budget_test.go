package spend

import (
	"testing"
	"time"
)

func TestBudgetPerDay(t *testing.T) {
	june1 := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	june10 := time.Date(2026, time.June, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		budget Budget
		want   Micros
		wantOK bool
	}{
		{name: "daily", budget: Budget{Daily: 50_000_000}, want: 50_000_000, wantOK: true},
		{name: "daily wins over lifetime", budget: Budget{Daily: 5, Lifetime: 1000, Start: june1, End: june10}, want: 5, wantOK: true},
		{name: "lifetime over ten days", budget: Budget{Lifetime: 1000_000_000, Start: june1, End: june10}, want: 100_000_000, wantOK: true},
		{name: "lifetime for a single day", budget: Budget{Lifetime: 70, Start: june1, End: june1}, want: 70, wantOK: true},
		{name: "time of day is ignored", budget: Budget{Lifetime: 100, Start: june1.Add(23 * time.Hour), End: june10}, want: 10, wantOK: true},
		{name: "rounded down", budget: Budget{Lifetime: 109, Start: june1, End: june10}, want: 10, wantOK: true},
		{name: "no amount", budget: Budget{}},
		{name: "no end date", budget: Budget{Lifetime: 100, Start: june1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.budget.PerDay()
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("PerDay() = %d, %t, want %d, %t", int64(got), ok, tt.want, tt.wantOK)
			}
		})
	}
}
