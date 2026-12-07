package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithRateLimit(t *testing.T) {
	tests := []struct {
		name           string
		limited        bool
		wantStatus     int
		wantRetryAfter string
		wantCalled     bool
	}{
		{name: "allowed", limited: false, wantStatus: http.StatusOK, wantCalled: true},
		{name: "limited", limited: true, wantStatus: http.StatusTooManyRequests, wantRetryAfter: "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
			handler := withRateLimit(next, func() bool { return tt.limited })
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns", nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if got := recorder.Header().Get("Retry-After"); got != tt.wantRetryAfter {
				t.Errorf("Retry-After = %q, want %q", got, tt.wantRetryAfter)
			}
			if called != tt.wantCalled {
				t.Errorf("next called = %t, want %t", called, tt.wantCalled)
			}
		})
	}
}
