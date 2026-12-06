package spend

import (
	"testing"
	"time"
)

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

func TestCampaignExcessAdGroupBudget(t *testing.T) {
	key := CampaignKey{Platform: "meta", ID: "c-1"}
	other := CampaignKey{Platform: "meta", ID: "c-2"}
	group := func(campaign CampaignKey, daily Micros) AdGroup {
		return AdGroup{Key: AdGroupKey{Campaign: campaign}, Status: StatusActive, Budget: Budget{Daily: daily}}
	}
	paused := group(key, 90)
	paused.Status = StatusPaused
	// 100 micros over ten days is 10 micros a day.
	lifetime := AdGroup{
		Key:      AdGroupKey{Campaign: key},
		Status:   StatusActive,
		Schedule: Schedule{Start: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, time.June, 10, 0, 0, 0, 0, time.UTC)},
		Budget:   Budget{Lifetime: 100},
	}

	tests := []struct {
		name   string
		daily  Micros
		groups []AdGroup
		want   Micros
		wantOK bool
	}{
		{name: "no ad groups", daily: 100, wantOK: true},
		{name: "below the campaign budget", daily: 100, groups: []AdGroup{group(key, 40), group(key, 50)}, wantOK: true},
		{name: "above the campaign budget", daily: 100, groups: []AdGroup{group(key, 60), group(key, 50)}, want: 10, wantOK: true},
		{name: "lifetime ad group uses its own schedule", daily: 100, groups: []AdGroup{group(key, 95), lifetime}, want: 5, wantOK: true},
		{name: "paused ad groups are ignored", daily: 100, groups: []AdGroup{group(key, 60), paused}, wantOK: true},
		{name: "other campaigns are ignored", daily: 100, groups: []AdGroup{group(key, 60), group(other, 90)}, wantOK: true},
		{name: "campaign without budget", groups: []AdGroup{group(key, 60)}},
		{name: "ad group without budget", daily: 100, groups: []AdGroup{group(key, 0)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Campaign{Key: key, Budget: Budget{Daily: tt.daily}}
			got, ok := c.ExcessAdGroupBudget(tt.groups)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("ExcessAdGroupBudget() = %d, %t, want %d, %t", int64(got), ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestCampaignCanActivate(t *testing.T) {
	key := CampaignKey{Platform: "meta", ID: "c-1"}
	group := func(id string, status Status, daily Micros) AdGroup {
		return AdGroup{Key: AdGroupKey{Campaign: key, ID: id}, Status: status, Budget: Budget{Daily: daily}}
	}
	running := group("g-1", StatusActive, 60)

	tests := []struct {
		name      string
		candidate AdGroup
		want      bool
	}{
		{name: "fits", candidate: group("g-2", StatusPaused, 30), want: true},
		{name: "fills the budget exactly", candidate: group("g-2", StatusPaused, 40), want: true},
		{name: "exceeds the budget", candidate: group("g-2", StatusPaused, 41)},
		{name: "already active is counted once", candidate: running, want: true},
		{name: "no budget", candidate: group("g-2", StatusPaused, 0)},
		{name: "other campaign", candidate: AdGroup{Budget: Budget{Daily: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Campaign{Key: key, Budget: Budget{Daily: 100}}
			groups := []AdGroup{running, tt.candidate}
			if got := c.CanActivate(tt.candidate, groups); got != tt.want {
				t.Errorf("CanActivate() = %t, want %t", got, tt.want)
			}
		})
	}
}
