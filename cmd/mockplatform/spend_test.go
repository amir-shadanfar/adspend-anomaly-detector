package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCampaignSpendHandler(t *testing.T) {
	// Fixed clock: yesterday is 4 June 2026.
	now := func() time.Time { return time.Date(2026, time.June, 5, 10, 0, 0, 0, time.UTC) }

	tests := []struct {
		name        string
		campaignID  string
		query       string
		wantStatus  int
		wantSpend   int64
		wantThrough string
	}{
		{name: "defaults to yesterday", campaignID: "c-1", wantStatus: http.StatusOK, wantSpend: 200_000_000, wantThrough: "2026-06-04"},
		{name: "explicit day", campaignID: "c-2", query: "?through=2026-06-03", wantStatus: http.StatusOK, wantSpend: 576_000_000, wantThrough: "2026-06-03"},
		{name: "stops at the end date", campaignID: "c-3", query: "?through=2026-12-31", wantStatus: http.StatusOK, wantSpend: 192_200_000, wantThrough: "2026-12-31"},
		{name: "before the start", campaignID: "c-1", query: "?through=2026-05-31", wantStatus: http.StatusOK, wantThrough: "2026-05-31"},
		{name: "invalid date", campaignID: "c-1", query: "?through=yesterday", wantStatus: http.StatusBadRequest},
		{name: "unknown campaign", campaignID: "zzz", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/"+tt.campaignID+"/spend"+tt.query, nil)
			request.SetPathValue("id", tt.campaignID)
			recorder := httptest.NewRecorder()

			newCampaignSpendHandler(now)(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got spendReport
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.CampaignID != tt.campaignID {
				t.Errorf("campaign = %q, want %q", got.CampaignID, tt.campaignID)
			}
			if got.SpendMicros != tt.wantSpend {
				t.Errorf("spend = %d, want %d", got.SpendMicros, tt.wantSpend)
			}
			if got.Through != tt.wantThrough {
				t.Errorf("through = %q, want %q", got.Through, tt.wantThrough)
			}
		})
	}
}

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
