package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientCampaigns(t *testing.T) {
	tests := []struct {
		name       string
		cursor     string
		limit      int
		wantQuery  string
		body       string
		wantIDs    []string
		wantCursor string
	}{
		{
			name:       "first page",
			limit:      2,
			wantQuery:  "limit=2",
			body:       `{"campaigns":[{"id":"c-1"},{"id":"c-2"}],"next_cursor":"c-2"}`,
			wantIDs:    []string{"c-1", "c-2"},
			wantCursor: "c-2",
		},
		{
			name:      "last page",
			cursor:    "c-2",
			limit:     2,
			wantQuery: "cursor=c-2&limit=2",
			body:      `{"campaigns":[{"id":"c-3"}]}`,
			wantIDs:   []string{"c-3"},
		},
		{
			name:      "platform defaults",
			wantQuery: "",
			body:      `{"campaigns":[]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.RawQuery; got != tt.wantQuery {
					t.Errorf("query = %q, want %q", got, tt.wantQuery)
				}
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			page, err := New(server.URL, nil).Campaigns(t.Context(), tt.cursor, tt.limit)
			if err != nil {
				t.Fatalf("Campaigns() error = %v", err)
			}

			if len(page.Campaigns) != len(tt.wantIDs) {
				t.Fatalf("got %d campaigns, want %d", len(page.Campaigns), len(tt.wantIDs))
			}
			for i, id := range tt.wantIDs {
				if page.Campaigns[i].ID != id {
					t.Errorf("campaign %d ID = %q, want %q", i, page.Campaigns[i].ID, id)
				}
			}
			if page.NextCursor != tt.wantCursor {
				t.Errorf("NextCursor = %q, want %q", page.NextCursor, tt.wantCursor)
			}
		})
	}
}

func TestClientCampaignsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	if _, err := New(server.URL, nil).Campaigns(t.Context(), "", 0); err == nil {
		t.Fatal("Campaigns() error = nil, want an error")
	}
}
