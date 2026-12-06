package main

import (
	"testing"
	"time"
)

func TestCampaignSpend(t *testing.T) {
	day := func(text string) time.Time {
		parsed, err := time.Parse(time.DateOnly, text)
		if err != nil {
			t.Fatalf("parse %q: %v", text, err)
		}
		return parsed
	}
	onBudget := campaign{ID: "x", DailyBudgetMicros: 100_000_000, StartDate: "2026-06-01", spendPermille: 1000}

	tests := []struct {
		name     string
		campaign campaign
		through  string
		want     int64
		wantErr  bool
	}{
		{name: "four days on budget", campaign: onBudget, through: "2026-06-04", want: 400_000_000},
		{name: "first day counts", campaign: onBudget, through: "2026-06-01", want: 100_000_000},
		{name: "before the start", campaign: onBudget, through: "2026-05-31"},
		{name: "overspending", campaign: campaign{DailyBudgetMicros: 100_000_000, StartDate: "2026-06-01", spendPermille: 1600}, through: "2026-06-02", want: 320_000_000},
		{name: "underspending", campaign: campaign{DailyBudgetMicros: 100_000_000, StartDate: "2026-06-01", spendPermille: 400}, through: "2026-06-02", want: 80_000_000},
		{name: "stops at the end date", campaign: campaign{DailyBudgetMicros: 100_000_000, StartDate: "2026-06-01", EndDate: "2026-06-03", spendPermille: 1000}, through: "2026-06-10", want: 300_000_000},
		{name: "open-ended keeps spending", campaign: onBudget, through: "2026-06-10", want: 1_000_000_000},
		{name: "invalid end date", campaign: campaign{ID: "x", StartDate: "2026-06-01", EndDate: "soon"}, through: "2026-06-02", wantErr: true},
		{name: "invalid start date", campaign: campaign{ID: "x", StartDate: "June 1"}, through: "2026-06-02", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := campaignSpend(tt.campaign, day(tt.through))
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error: %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("spend = %d, want %d", got, tt.want)
			}
		})
	}
}
