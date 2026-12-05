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
}

// campaignList is the response body of GET /campaigns.
type campaignList struct {
	Campaigns []campaign `json:"campaigns"`
}

// campaigns is the fixed data served by the mock platform.
var campaigns = []campaign{
	{ID: "c-1", Name: "Summer sale", Status: "active", Currency: "EUR", DailyBudgetMicros: 50_000_000},
	{ID: "c-2", Name: "Brand search", Status: "active", Currency: "EUR", DailyBudgetMicros: 120_000_000},
	{ID: "c-3", Name: "Winter teaser", Status: "paused", Currency: "EUR", DailyBudgetMicros: 15_500_000},
}

// handleCampaigns returns all campaigns as JSON.
func handleCampaigns(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// These types always encode, so only the write to the client can fail.
	_ = json.NewEncoder(w).Encode(campaignList{Campaigns: campaigns})
}
