package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// spendReport is the response body of the spend endpoints.
type spendReport struct {
	ID          string `json:"id"`
	SpendMicros int64  `json:"spend_micros"`
	Through     string `json:"through"` // YYYY-MM-DD, the last day included
}

// spendLookup returns the spend of the item with the given ID up to and
// including the day through. found is false if there is no such item.
type spendLookup func(id string, through time.Time) (spend int64, found bool, err error)

// newSpendHandler returns a handler that reports the spend of the item named by
// the {id} part of the URL. The optional query parameter through is the last day
// to include; it defaults to yesterday, because the spend of the current day is
// not final. now supplies the current time, so tests can fix it.
//
// Each level reports its own spend, so the spend of a campaign does not have to
// equal the sum of the spend of its ad groups.
func newSpendHandler(now func() time.Time, lookup spendLookup) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		through, err := parseThrough(r.URL.Query().Get("through"), now())
		if err != nil {
			http.Error(w, "invalid through date", http.StatusBadRequest)
			return
		}

		spend, found, err := lookup(id, through)
		if !found {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if err != nil {
			// The sample data is wrong, which is a server problem.
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		// These types always encode, so only the write to the client can fail.
		_ = json.NewEncoder(w).Encode(spendReport{
			ID:          id,
			SpendMicros: spend,
			Through:     through.Format(time.DateOnly),
		})
	}
}

// campaignSpendByID is the spendLookup for campaigns.
func campaignSpendByID(id string, through time.Time) (int64, bool, error) {
	index := findCampaign(id)
	if index < 0 {
		return 0, false, nil
	}
	spend, err := campaignSpend(campaigns[index], through)
	return spend, true, err
}

// adGroupSpendByID is the spendLookup for ad groups.
func adGroupSpendByID(id string, through time.Time) (int64, bool, error) {
	index := findAdGroup(id)
	if index < 0 {
		return 0, false, nil
	}
	spend, err := adGroupSpend(adGroups[index], through)
	return spend, true, err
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
// to and including the day through, in micros. See spendThrough.
func campaignSpend(c campaign, through time.Time) (int64, error) {
	return spendThrough(c.ID, c.StartDate, c.EndDate, c.DailyBudgetMicros, c.spendPermille, through)
}

// adGroupSpend returns the total the ad group has spent from its start date up
// to and including the day through, in micros. See spendThrough.
func adGroupSpend(g adGroup, through time.Time) (int64, error) {
	return spendThrough(g.ID, g.StartDate, g.EndDate, g.DailyBudgetMicros, g.spendPermille, through)
}

// spendThrough returns the spend of an item that runs from startDate to endDate
// (empty if open-ended) and spends permille thousandths of its daily budget each
// day. Nothing is spent after the end date. It is computed from the dates, so
// the same request always gives the same answer. An item that has not started
// yet has spent nothing. id only labels errors.
func spendThrough(id, startDate, endDate string, dailyBudgetMicros, permille int64, through time.Time) (int64, error) {
	start, err := time.Parse(time.DateOnly, startDate)
	if err != nil {
		return 0, fmt.Errorf("%s: start date: %w", id, err)
	}
	last := through
	if endDate != "" {
		end, err := time.Parse(time.DateOnly, endDate)
		if err != nil {
			return 0, fmt.Errorf("%s: end date: %w", id, err)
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
	return dailyBudgetMicros * days * permille / 1000, nil
}
