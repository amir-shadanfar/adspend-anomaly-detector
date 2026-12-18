package platform

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientCampaignSpend(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		through   time.Time
		wantPath  string
		wantQuery string
	}{
		{
			name:      "with a day",
			id:        "c-1",
			through:   time.Date(2026, time.June, 10, 0, 0, 0, 0, time.UTC),
			wantPath:  "/campaigns/c-1/spend",
			wantQuery: "through=2026-06-10",
		},
		{
			name:     "platform default day",
			id:       "c-1",
			wantPath: "/campaigns/c-1/spend",
		},
		{
			name:     "id with a slash stays one path segment",
			id:       "a/b",
			wantPath: "/campaigns/a%2Fb/spend",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.EscapedPath(); got != tt.wantPath {
					t.Errorf("path = %q, want %q", got, tt.wantPath)
				}
				if got := r.URL.RawQuery; got != tt.wantQuery {
					t.Errorf("query = %q, want %q", got, tt.wantQuery)
				}
				_, _ = w.Write([]byte(`{"id":"c-1","spend_micros":500000000,"through":"2026-06-10"}`))
			}))
			defer server.Close()

			got, err := New(server.URL, nil).CampaignSpend(t.Context(), tt.id, tt.through)
			if err != nil {
				t.Fatalf("CampaignSpend() error = %v", err)
			}

			want := SpendReport{ID: "c-1", SpendMicros: 500_000_000, Through: "2026-06-10"}
			if got != want {
				t.Errorf("report = %+v, want %+v", got, want)
			}
		})
	}
}

func TestClientCampaignSpendNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	_, err := New(server.URL, nil).CampaignSpend(t.Context(), "c-9", time.Time{})

	var statusErr *StatusError
	if !errors.As(err, &statusErr) || statusErr.StatusCode != http.StatusNotFound {
		t.Errorf("error = %v, want a *StatusError with status 404", err)
	}
}
