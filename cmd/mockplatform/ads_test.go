package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestHandleAds(t *testing.T) {
	tests := []struct {
		name       string
		adGroupID  string
		wantStatus int
		wantIDs    []string
	}{
		{name: "two ads", adGroupID: "g-1", wantStatus: http.StatusOK, wantIDs: []string{"a-1", "a-2"}},
		{name: "ad group without ads", adGroupID: "g-4", wantStatus: http.StatusOK},
		{name: "unknown ad group", adGroupID: "zzz", wantStatus: http.StatusNotFound},
		{name: "campaign id is not an ad group id", adGroupID: "c-1", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/adgroups/"+tt.adGroupID+"/ads", nil)
			// The handler is called directly, so the mux does not fill in {id}.
			request.SetPathValue("id", tt.adGroupID)
			recorder := httptest.NewRecorder()

			handleAds(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}

			var got adList
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.Ads == nil {
				t.Error("ads is null, want a list")
			}
			var gotIDs []string
			for _, a := range got.Ads {
				gotIDs = append(gotIDs, a.ID)
			}
			if !slices.Equal(gotIDs, tt.wantIDs) {
				t.Errorf("IDs = %v, want %v", gotIDs, tt.wantIDs)
			}
		})
	}
}
