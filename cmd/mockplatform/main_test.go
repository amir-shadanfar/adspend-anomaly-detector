package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewHandlerFaults(t *testing.T) {
	// Every platform request is rate limited.
	handler := newHandler(faultSettings{rateLimit: 1})

	tests := []struct {
		path       string
		wantStatus int
	}{
		{path: "/healthz", wantStatus: http.StatusOK},
		{path: "/version", wantStatus: http.StatusOK},
		{path: "/campaigns", wantStatus: http.StatusTooManyRequests},
		{path: "/campaigns/c-1/spend", wantStatus: http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}

func TestNewHandlerServesThePlatform(t *testing.T) {
	handler := newHandler(faultSettings{})
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/adgroups/g-1/ads", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}
