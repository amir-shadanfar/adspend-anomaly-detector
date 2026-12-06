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
}

// adList is the response body of GET /adgroups/{id}/ads.
type adList struct {
	Ads []ad `json:"ads"`
}

// ads is the fixed data served by the mock platform.
var ads = []ad{
	{ID: "a-1", AdGroupID: "g-1", Name: "Banner 300x250", Status: "active"},
	{ID: "a-2", AdGroupID: "g-1", Name: "Banner 728x90", Status: "paused"},
	{ID: "a-3", AdGroupID: "g-2", Name: "Banner 300x250", Status: "active"},
	{ID: "a-4", AdGroupID: "g-3", Name: "Text ad", Status: "active"},
	{ID: "a-5", AdGroupID: "g-3", Name: "Text ad with extension", Status: "active"},
}

// handleAds returns the ads of the ad group named in the URL.
func handleAds(w http.ResponseWriter, r *http.Request) {
	adGroupID := r.PathValue("id")
	if findAdGroup(adGroupID) < 0 {
		http.Error(w, "unknown ad group", http.StatusNotFound)
		return
	}

	// An empty, non-nil slice is encoded as [] and a nil slice as null.
	list := adList{Ads: []ad{}}
	for _, a := range ads {
		if a.AdGroupID == adGroupID {
			list.Ads = append(list.Ads, a)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	// These types always encode, so only the write to the client can fail.
	_ = json.NewEncoder(w).Encode(list)
}
