package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// spendReport is the response body of GET /campaigns/{id}/spend.
type spendReport struct {
	CampaignID  string `json:"campaign_id"`
	SpendMicros int64  `json:"spend_micros"`
	Through     string `json:"through"` // YYYY-MM-DD, the last day included
}

// newCampaignSpendHandler returns the handler of GET /campaigns/{id}/spend. The
// optional query parameter through is the last day to include; it defaults to
// yesterday, because the spend of the current day is not final. now supplies
// the current time, so tests can fix it.
func newCampaignSpendHandler(now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		index := findCampaign(r.PathValue("id"))
		if index < 0 {
			http.Error(w, "unknown campaign", http.StatusNotFound)
			return
		}

		through, err := parseThrough(r.URL.Query().Get("through"), now())
		if err != nil {
			http.Error(w, "invalid through date", http.StatusBadRequest)
			return
		}

		spend, err := campaignSpend(campaigns[index], through)
		if err != nil {
			// The sample data is wrong, which is a server problem.
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		// These types always encode, so only the write to the client can fail.
		_ = json.NewEncoder(w).Encode(spendReport{
			CampaignID:  campaigns[index].ID,
			SpendMicros: spend,
			Through:     through.Format(time.DateOnly),
		})
	}
}

// parseThrough returns the day named by text as midnight UTC. If text is
// empty, it returns the day before now.
func parseThrough(text string, now time.Time) (time.Time, error) {
	if text == "" {
		year, month, day := now.UTC().AddDate(0, 0, -1).Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC), nil
	}
	return time.Parse(time.DateOnly, text)
}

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
