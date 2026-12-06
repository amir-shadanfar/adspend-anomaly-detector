package main

import (
	"testing"
	"time"

	"github.com/amir-shadanfar/adspend-anomaly-detector/internal/spend"
)

// The sample data must follow the rules a real platform enforces, so tests that
// use it are not built on an impossible setup.
func TestMockDataIsConsistent(t *testing.T) {
	schedule := func(start, end string) spend.Schedule {
		var s spend.Schedule
		var err error
		if s.Start, err = time.Parse(time.DateOnly, start); err != nil {
			t.Fatalf("start date %q: %v", start, err)
		}
		if end != "" {
			if s.End, err = time.Parse(time.DateOnly, end); err != nil {
				t.Fatalf("end date %q: %v", end, err)
			}
		}
		return s
	}

	t.Run("ad groups run within their campaign", func(t *testing.T) {
		for _, g := range adGroups {
			index := findCampaign(g.CampaignID)
			if index < 0 {
				t.Fatalf("ad group %s: unknown campaign %s", g.ID, g.CampaignID)
			}
			c := campaigns[index]
			if !schedule(g.StartDate, g.EndDate).Within(schedule(c.StartDate, c.EndDate)) {
				t.Errorf("ad group %s is not within the dates of campaign %s", g.ID, c.ID)
			}
		}
	})

	t.Run("ads run within their ad group", func(t *testing.T) {
		for _, a := range ads {
			index := findAdGroup(a.AdGroupID)
			if index < 0 {
				t.Fatalf("ad %s: unknown ad group %s", a.ID, a.AdGroupID)
			}
			g := adGroups[index]
			if !schedule(a.StartDate, a.EndDate).Within(schedule(g.StartDate, g.EndDate)) {
				t.Errorf("ad %s is not within the dates of ad group %s", a.ID, g.ID)
			}
		}
	})

	t.Run("active ad group budgets stay within the campaign budget", func(t *testing.T) {
		total := map[string]int64{}
		for _, g := range adGroups {
			if g.Status == "active" {
				total[g.CampaignID] += g.DailyBudgetMicros
			}
		}
		for _, c := range campaigns {
			if total[c.ID] > c.DailyBudgetMicros {
				t.Errorf("campaign %s: ad groups use %d, budget is %d", c.ID, total[c.ID], c.DailyBudgetMicros)
			}
		}
	})
}
