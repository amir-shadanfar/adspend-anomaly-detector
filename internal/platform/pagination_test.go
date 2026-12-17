package platform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestClientAllCampaigns(t *testing.T) {
	pages := map[string]string{
		"":    `{"campaigns":[{"id":"c-1"},{"id":"c-2"}],"next_cursor":"c-2"}`,
		"c-2": `{"campaigns":[{"id":"c-3"}]}`,
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(pages[r.URL.Query().Get("cursor")]))
	}))
	defer server.Close()

	got, err := New(server.URL, nil).AllCampaigns(t.Context(), 2)
	if err != nil {
		t.Fatalf("AllCampaigns() error = %v", err)
	}

	wantIDs := []string{"c-1", "c-2", "c-3"}
	if len(got) != len(wantIDs) {
		t.Fatalf("got %d campaigns, want %d", len(got), len(wantIDs))
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Errorf("campaign %d ID = %q, want %q", i, got[i].ID, id)
		}
	}
	if n := requests.Load(); n != 2 {
		t.Errorf("requests = %d, want 2", n)
	}
}

func TestClientAllCampaignsStuckCursor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"campaigns":[{"id":"c-1"}],"next_cursor":"c-1"}`))
	}))
	defer server.Close()

	if _, err := New(server.URL, nil).AllCampaigns(t.Context(), 1); err == nil {
		t.Fatal("AllCampaigns() error = nil, want an error for a cursor that does not advance")
	}
}

func TestClientAllCampaignsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		cancel() // the caller gives up while the first page is on its way
		_, _ = w.Write([]byte(`{"campaigns":[{"id":"c-1"}],"next_cursor":"c-1"}`))
	}))
	defer server.Close()

	_, err := New(server.URL, nil).AllCampaigns(ctx, 1)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	if n := requests.Load(); n != 1 {
		t.Errorf("requests = %d, want 1", n)
	}
}
