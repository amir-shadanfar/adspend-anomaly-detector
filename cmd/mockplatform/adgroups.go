package main

import (
	"encoding/json"
	"net/http"
)

// adGroup is an ad group as the mock platform API returns it.
type adGroup struct {
	ID                string `json:"id"`
	CampaignID        string `json:"campaign_id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
	DailyBudgetMicros int64  `json:"daily_budget_micros"`
	StartDate         string `json:"start_date"`         // YYYY-MM-DD
	EndDate           string `json:"end_date,omitempty"` // YYYY-MM-DD, empty if open-ended

	// spendPermille is how much of its daily budget the ad group really spends,
	// in thousandths: 1000 is exactly on budget. It is not part of the API.
	spendPermille int64
}

// adGroupList is the response body of GET /campaigns/{id}/adgroups.
type adGroupList struct {
	AdGroups []adGroup `json:"ad_groups"`
	// NextCursor is left out of the response on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// adGroups is the fixed data served by the mock platform. The budgets of the
// active ad groups of a campaign stay within the budget of the campaign.
var adGroups = []adGroup{
	{ID: "g-1", CampaignID: "c-1", Name: "Germany", Status: "active", DailyBudgetMicros: 30_000_000, StartDate: "2026-06-01", EndDate: "2026-08-31", spendPermille: 1000},
	{ID: "g-2", CampaignID: "c-1", Name: "Austria", Status: "active", DailyBudgetMicros: 20_000_000, StartDate: "2026-06-01", EndDate: "2026-08-31", spendPermille: 1000},
	{ID: "g-3", CampaignID: "c-2", Name: "Brand terms", Status: "active", DailyBudgetMicros: 70_000_000, StartDate: "2026-06-01", spendPermille: 1500},
	{ID: "g-4", CampaignID: "c-2", Name: "Competitor terms", Status: "active", DailyBudgetMicros: 40_000_000, StartDate: "2026-06-01", spendPermille: 1800},
	{ID: "g-5", CampaignID: "c-2", Name: "Generic terms", Status: "paused", DailyBudgetMicros: 30_000_000, StartDate: "2026-06-15", spendPermille: 500},
}

// findAdGroup returns the position of the ad group with the given ID,
// or -1 if there is none.
func findAdGroup(id string) int {
	for i, g := range adGroups {
		if g.ID == id {
			return i
		}
	}
	return -1
}

// handleAdGroups returns one page of the ad groups of the campaign named in
// the URL. It accepts the same limit and cursor parameters as handleCampaigns.
func handleAdGroups(w http.ResponseWriter, r *http.Request) {
	campaignID := r.PathValue("id")
	if findCampaign(campaignID) < 0 {
		http.Error(w, "unknown campaign", http.StatusNotFound)
		return
	}

	// An empty, non-nil slice is encoded as [] and a nil slice as null.
	groups := []adGroup{}
	for _, g := range adGroups {
		if g.CampaignID == campaignID {
			groups = append(groups, g)
		}
	}

	idAt := func(i int) string { return groups[i].ID }
	page, err := newPageRange(r.URL.Query(), len(groups), idAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	list := adGroupList{AdGroups: groups[page.start:page.end], NextCursor: page.next}

	w.Header().Set("Content-Type", "application/json")
	// These types always encode, so only the write to the client can fail.
	_ = json.NewEncoder(w).Encode(list)
}
