package spend

import "testing"

func TestCampaignActive(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   bool
	}{
		{name: "active", status: StatusActive, want: true},
		{name: "paused", status: StatusPaused, want: false},
		{name: "unset", status: "", want: false},
		{name: "unknown", status: "archived", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Campaign{Status: tt.status}
			if got := c.Active(); got != tt.want {
				t.Errorf("Active() with status %q = %t, want %t", tt.status, got, tt.want)
			}
		})
	}
}
