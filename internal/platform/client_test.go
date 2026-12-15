package platform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
	}{
		{name: "ok", status: http.StatusOK, body: `{"name":"c-1"}`, wantName: "c-1"},
		{name: "server error", status: http.StatusInternalServerError, body: "server error", wantErr: true},
		{name: "not found", status: http.StatusNotFound, body: "not found", wantErr: true},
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
			if got.Name != tt.wantName {
				t.Errorf("name = %q, want %q", got.Name, tt.wantName)
			}
		})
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
