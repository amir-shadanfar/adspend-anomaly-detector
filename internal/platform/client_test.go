package platform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type sample struct {
	Name string `json:"name"`
}

func TestClientGet(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantName string
		wantErr  bool
		// wantStatus is the code expected in a StatusError, 0 if the error is not one.
		wantStatus int
	}{
		{name: "ok", status: http.StatusOK, body: `{"name":"c-1"}`, wantName: "c-1"},
		{name: "server error", status: http.StatusInternalServerError, body: "server error", wantErr: true, wantStatus: http.StatusInternalServerError},
		{name: "rate limited", status: http.StatusTooManyRequests, body: "slow down", wantErr: true, wantStatus: http.StatusTooManyRequests},
		{name: "not found", status: http.StatusNotFound, body: "not found", wantErr: true, wantStatus: http.StatusNotFound},
		{name: "invalid json", status: http.StatusOK, body: `{"name":`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			var got sample
			err := New(server.URL, nil).get(t.Context(), "/campaigns", &got)

			if (err != nil) != tt.wantErr {
				t.Fatalf("get() error = %v, want error: %t", err, tt.wantErr)
			}
			var statusErr *StatusError
			if gotStatus := errors.As(err, &statusErr); gotStatus != (tt.wantStatus != 0) {
				t.Fatalf("errors.As(StatusError) = %t for error %v, want %t", gotStatus, err, tt.wantStatus != 0)
			}
			if statusErr != nil && statusErr.StatusCode != tt.wantStatus {
				t.Errorf("status code = %d, want %d", statusErr.StatusCode, tt.wantStatus)
			}
			if got.Name != tt.wantName {
				t.Errorf("name = %q, want %q", got.Name, tt.wantName)
			}
		})
	}
}

func TestClientGetRetryAfter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	var got sample
	err := New(server.URL, nil).get(t.Context(), "/campaigns", &got)

	var statusErr *StatusError
	if !errors.As(err, &statusErr) {
		t.Fatalf("error = %v, want a *StatusError", err)
	}
	if want := 2 * time.Second; statusErr.RetryAfter != want {
		t.Errorf("RetryAfter = %v, want %v", statusErr.RetryAfter, want)
	}
}

func TestClientGetCancelled(t *testing.T) {
	requested := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		requested = true
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel() // the caller has already given up

	var got sample
	err := New(server.URL, nil).get(ctx, "/campaigns", &got)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if requested {
		t.Error("the server received a request from a cancelled context")
	}
}
