package platform

import (
	"testing"
	"time"
)

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, time.October, 21, 7, 27, 0, 0, time.UTC)
	tests := []struct {
		name   string
		header string
		want   time.Duration
	}{
		{name: "seconds", header: "3", want: 3 * time.Second},
		{name: "zero", header: "0", want: 0},
		{name: "missing", header: "", want: 0},
		{name: "negative", header: "-5", want: 0},
		{name: "not a number", header: "soon", want: 0},
		{name: "http date in the future", header: "Wed, 21 Oct 2026 07:28:00 GMT", want: time.Minute},
		{name: "http date in the past", header: "Wed, 21 Oct 2026 07:26:00 GMT", want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseRetryAfter(tt.header, now); got != tt.want {
				t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}
