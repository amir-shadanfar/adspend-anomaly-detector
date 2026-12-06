package main

import (
	"fmt"
	"time"
)

// campaignSpend returns the total the campaign has spent from its start date up
// to and including the day through, in micros. Nothing is spent after the end
// date, if there is one. It is computed from the dates, so the same request
// always gives the same answer. A campaign that has not started yet has spent
// nothing.
func campaignSpend(c campaign, through time.Time) (int64, error) {
	start, err := time.Parse(time.DateOnly, c.StartDate)
	if err != nil {
		return 0, fmt.Errorf("campaign %s: start date: %w", c.ID, err)
	}
	last := through
	if c.EndDate != "" {
		end, err := time.Parse(time.DateOnly, c.EndDate)
		if err != nil {
			return 0, fmt.Errorf("campaign %s: end date: %w", c.ID, err)
		}
		if end.Before(last) {
			last = end
		}
	}
	// All days are midnight UTC, so the difference is a whole number of days.
	days := int64(last.Sub(start)/(24*time.Hour)) + 1
	if days < 1 {
		return 0, nil
	}
	return c.DailyBudgetMicros * days * c.spendPermille / 1000, nil
}
