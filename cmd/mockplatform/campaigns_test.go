package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestHandleCampaigns(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantIDs    []string
		wantNext   string
	}{
		{name: "no parameters", query: "", wantStatus: http.StatusOK, wantIDs: []string{"c-1", "c-2", "c-3"}},
		{name: "first page", query: "?limit=2", wantStatus: http.StatusOK, wantIDs: []string{"c-1", "c-2"}, wantNext: "c-2"},
		{name: "last page", query: "?limit=2&cursor=c-2", wantStatus: http.StatusOK, wantIDs: []string{"c-3"}},
		{name: "after the last campaign", query: "?cursor=c-3", wantStatus: http.StatusOK},
		{name: "limit zero", query: "?limit=0", wantStatus: http.StatusBadRequest},
		{name: "limit not a number", query: "?limit=abc", wantStatus: http.StatusBadRequest},
		{name: "cursor of a removed campaign", query: "?cursor=c-0", wantStatus: http.StatusOK, wantIDs: []string{"c-1", "c-2", "c-3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns"+tt.query, nil)
			recorder := httptest.NewRecorder()

			handleCampaigns(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got campaignList
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			var gotIDs []string
			for _, c := range got.Campaigns {
				gotIDs = append(gotIDs, c.ID)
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
