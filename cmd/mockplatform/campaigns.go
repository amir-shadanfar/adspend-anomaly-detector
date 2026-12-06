package main

import (
	"encoding/json"
	"net/http"
)

// campaign is a campaign as the mock platform API returns it.
type campaign struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
	Currency          string `json:"currency"`
	DailyBudgetMicros int64  `json:"daily_budget_micros"`
	StartDate         string `json:"start_date"`         // YYYY-MM-DD
	EndDate           string `json:"end_date,omitempty"` // YYYY-MM-DD, empty if open-ended

	// spendPermille is how much of its daily budget the campaign really spends,
	// in thousandths: 1000 is exactly on budget. It is not part of the API.
	spendPermille int64
}

// campaignList is the response body of GET /campaigns.
type campaignList struct {
	Campaigns []campaign `json:"campaigns"`
	// NextCursor is left out of the response on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// campaigns is the fixed data served by the mock platform.
var campaigns = []campaign{
	{ID: "c-1", Name: "Summer sale", Status: "active", Currency: "EUR", DailyBudgetMicros: 50_000_000, StartDate: "2026-06-01", EndDate: "2026-08-31", spendPermille: 1000},
	{ID: "c-2", Name: "Brand search", Status: "active", Currency: "EUR", DailyBudgetMicros: 120_000_000, StartDate: "2026-06-01", spendPermille: 1600},
	{ID: "c-3", Name: "Winter teaser", Status: "paused", Currency: "EUR", DailyBudgetMicros: 15_500_000, StartDate: "2026-05-15", EndDate: "2026-06-14", spendPermille: 400},
}

// handleCampaigns returns one page of campaigns as JSON. The optional query
// parameters are limit, the page size, and cursor, the next_cursor value of
// the previous page.
func handleCampaigns(w http.ResponseWriter, r *http.Request) {
	idAt := func(i int) string { return campaigns[i].ID }
	page, err := newPageRange(r.URL.Query(), len(campaigns), idAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	list := campaignList{Campaigns: campaigns[page.start:page.end], NextCursor: page.next}

	w.Header().Set("Content-Type", "application/json")
	// These types always encode, so only the write to the client can fail.
	_ = json.NewEncoder(w).Encode(list)
}

// findCampaign returns the position of the campaign with the given ID,
// or -1 if there is none.
func findCampaign(id string) int {
	for i, c := range campaigns {
		if c.ID == id {
			return i
		}
	}
	return -1
}
