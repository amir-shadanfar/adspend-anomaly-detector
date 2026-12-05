package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

// campaign is a campaign as the mock platform API returns it.
type campaign struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
	Currency          string `json:"currency"`
	DailyBudgetMicros int64  `json:"daily_budget_micros"`
}

// campaignList is the response body of GET /campaigns.
type campaignList struct {
	Campaigns []campaign `json:"campaigns"`
	// NextCursor is left out of the response on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// campaigns is the fixed data served by the mock platform.
var campaigns = []campaign{
	{ID: "c-1", Name: "Summer sale", Status: "active", Currency: "EUR", DailyBudgetMicros: 50_000_000},
	{ID: "c-2", Name: "Brand search", Status: "active", Currency: "EUR", DailyBudgetMicros: 120_000_000},
	{ID: "c-3", Name: "Winter teaser", Status: "paused", Currency: "EUR", DailyBudgetMicros: 15_500_000},
}

// handleCampaigns returns one page of campaigns as JSON. The optional query
// parameters are limit, the page size, and cursor, the next_cursor value of
// the previous page.
func handleCampaigns(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	limit, ok := parseLimit(query.Get("limit"))
	if !ok {
		http.Error(w, "invalid limit", http.StatusBadRequest)
		return
	}

	start := 0
	if cursor := query.Get("cursor"); cursor != "" {
		index := findCampaign(cursor)
		if index < 0 {
			http.Error(w, "unknown cursor", http.StatusBadRequest)
			return
		}
		start = index + 1
	}

	end := min(start+limit, len(campaigns))
	page := campaignList{Campaigns: campaigns[start:end]}
	if end < len(campaigns) {
		page.NextCursor = campaigns[end-1].ID
	}

	w.Header().Set("Content-Type", "application/json")
	// These types always encode, so only the write to the client can fail.
	_ = json.NewEncoder(w).Encode(page)
}

// parseLimit returns the page size requested by text, which may be empty.
// The second result is false if text is not a number from 1 to maxLimit.
func parseLimit(text string) (int, bool) {
	if text == "" {
		return defaultLimit, true
	}
	limit, err := strconv.Atoi(text)
	if err != nil || limit < 1 || limit > maxLimit {
		return 0, false
	}
	return limit, true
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
