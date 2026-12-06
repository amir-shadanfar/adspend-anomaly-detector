package main

import (
	"encoding/json"
	"net/http"
)

// ad is an ad as the mock platform API returns it.
type ad struct {
	ID        string `json:"id"`
	AdGroupID string `json:"ad_group_id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	StartDate string `json:"start_date"`         // YYYY-MM-DD
	EndDate   string `json:"end_date,omitempty"` // YYYY-MM-DD, empty if open-ended
}

// adList is the response body of GET /adgroups/{id}/ads.
type adList struct {
	Ads []ad `json:"ads"`
	// NextCursor is left out of the response on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// ads is the fixed data served by the mock platform.
var ads = []ad{
	{ID: "a-1", AdGroupID: "g-1", Name: "Banner 300x250", Status: "active", StartDate: "2026-06-01", EndDate: "2026-08-31"},
	{ID: "a-2", AdGroupID: "g-1", Name: "Banner 728x90", Status: "paused", StartDate: "2026-06-15", EndDate: "2026-07-31"},
	{ID: "a-3", AdGroupID: "g-2", Name: "Banner 300x250", Status: "active", StartDate: "2026-06-01", EndDate: "2026-08-31"},
	{ID: "a-4", AdGroupID: "g-3", Name: "Text ad", Status: "active", StartDate: "2026-06-01"},
	{ID: "a-5", AdGroupID: "g-3", Name: "Text ad with extension", Status: "active", StartDate: "2026-07-01", EndDate: "2026-09-30"},
}

// handleAds returns one page of the ads of the ad group named in the URL. It
// accepts the same limit and cursor parameters as handleCampaigns.
func handleAds(w http.ResponseWriter, r *http.Request) {
	adGroupID := r.PathValue("id")
	if findAdGroup(adGroupID) < 0 {
		http.Error(w, "unknown ad group", http.StatusNotFound)
		return
	}

	// An empty, non-nil slice is encoded as [] and a nil slice as null.
	groupAds := []ad{}
	for _, a := range ads {
		if a.AdGroupID == adGroupID {
			groupAds = append(groupAds, a)
		}
	}

	idAt := func(i int) string { return groupAds[i].ID }
	page, err := newPageRange(r.URL.Query(), len(groupAds), idAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	list := adList{Ads: groupAds[page.start:page.end], NextCursor: page.next}

	w.Header().Set("Content-Type", "application/json")
	// These types always encode, so only the write to the client can fail.
	_ = json.NewEncoder(w).Encode(list)
}
