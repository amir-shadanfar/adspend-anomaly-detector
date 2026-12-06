package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestHandleAdGroups(t *testing.T) {
	tests := []struct {
		name       string
		campaignID string
		query      string
		wantStatus int
		wantIDs    []string
		wantNext   string
	}{
		{name: "two ad groups", campaignID: "c-1", wantStatus: http.StatusOK, wantIDs: []string{"g-1", "g-2"}},
		{name: "paused ad group included", campaignID: "c-2", wantStatus: http.StatusOK, wantIDs: []string{"g-3", "g-4", "g-5"}},
		{name: "first page", campaignID: "c-2", query: "?limit=2", wantStatus: http.StatusOK, wantIDs: []string{"g-3", "g-4"}, wantNext: "g-4"},
		{name: "last page", campaignID: "c-2", query: "?limit=2&cursor=g-4", wantStatus: http.StatusOK, wantIDs: []string{"g-5"}},
		{name: "cursor of another campaign", campaignID: "c-2", query: "?cursor=g-1", wantStatus: http.StatusOK, wantIDs: []string{"g-3", "g-4", "g-5"}},
		{name: "invalid limit", campaignID: "c-2", query: "?limit=0", wantStatus: http.StatusBadRequest},
		{name: "campaign without ad groups", campaignID: "c-3", wantStatus: http.StatusOK},
		{name: "unknown campaign", campaignID: "zzz", wantStatus: http.StatusNotFound},
		{name: "empty campaign id", campaignID: "", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/"+tt.campaignID+"/adgroups"+tt.query, nil)
			// The handler is called directly, so the mux does not fill in {id}.
			request.SetPathValue("id", tt.campaignID)
			recorder := httptest.NewRecorder()

			handleAdGroups(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got adGroupList
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.AdGroups == nil {
				t.Error("ad_groups is null, want a list")
			}
			var gotIDs []string
			for _, g := range got.AdGroups {
				gotIDs = append(gotIDs, g.ID)
			}
			if !slices.Equal(gotIDs, tt.wantIDs) {
				t.Errorf("IDs = %v, want %v", gotIDs, tt.wantIDs)
			}
			if got.NextCursor != tt.wantNext {
				t.Errorf("next cursor = %q, want %q", got.NextCursor, tt.wantNext)
			}
		})
	}
}
