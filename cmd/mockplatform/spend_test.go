package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSpendHandler(t *testing.T) {
	// Fixed clock: yesterday is 4 June 2026.
	now := func() time.Time { return time.Date(2026, time.June, 5, 10, 0, 0, 0, time.UTC) }

	tests := []struct {
		name        string
		lookup      spendLookup
		id          string
		query       string
		wantStatus  int
		wantSpend   int64
		wantThrough string
	}{
		{name: "campaign defaults to yesterday", lookup: campaignSpendByID, id: "c-1", wantStatus: http.StatusOK, wantSpend: 200_000_000, wantThrough: "2026-06-04"},
		{name: "campaign explicit day", lookup: campaignSpendByID, id: "c-2", query: "?through=2026-06-03", wantStatus: http.StatusOK, wantSpend: 576_000_000, wantThrough: "2026-06-03"},
		{name: "campaign stops at the end date", lookup: campaignSpendByID, id: "c-3", query: "?through=2026-12-31", wantStatus: http.StatusOK, wantSpend: 192_200_000, wantThrough: "2026-12-31"},
		{name: "campaign before the start", lookup: campaignSpendByID, id: "c-1", query: "?through=2026-05-31", wantStatus: http.StatusOK, wantThrough: "2026-05-31"},
		{name: "campaign invalid date", lookup: campaignSpendByID, id: "c-1", query: "?through=yesterday", wantStatus: http.StatusBadRequest},
		{name: "unknown campaign", lookup: campaignSpendByID, id: "zzz", wantStatus: http.StatusNotFound},
		{name: "ad group on budget", lookup: adGroupSpendByID, id: "g-1", wantStatus: http.StatusOK, wantSpend: 120_000_000, wantThrough: "2026-06-04"},
		{name: "ad group overspending", lookup: adGroupSpendByID, id: "g-4", query: "?through=2026-06-02", wantStatus: http.StatusOK, wantSpend: 144_000_000, wantThrough: "2026-06-02"},
		{name: "ad group not started", lookup: adGroupSpendByID, id: "g-5", wantStatus: http.StatusOK, wantThrough: "2026-06-04"},
		{name: "campaign id is not an ad group id", lookup: adGroupSpendByID, id: "c-1", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/spend/"+tt.id+tt.query, nil)
			request.SetPathValue("id", tt.id)
			recorder := httptest.NewRecorder()

			newSpendHandler(now, tt.lookup)(recorder, request)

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
			if got.ID != tt.id {
				t.Errorf("id = %q, want %q", got.ID, tt.id)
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
