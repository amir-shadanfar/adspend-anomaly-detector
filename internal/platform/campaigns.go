package platform

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Campaign is a campaign as the platform API returns it.
type Campaign struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
	Currency          string `json:"currency"`
	DailyBudgetMicros int64  `json:"daily_budget_micros"`
	StartDate         string `json:"start_date"`         // YYYY-MM-DD
	EndDate           string `json:"end_date,omitempty"` // YYYY-MM-DD, empty if open-ended
}

// CampaignPage is one page of campaigns.
type CampaignPage struct {
	Campaigns []Campaign `json:"campaigns"`
	// NextCursor is empty on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

// Campaigns fetches one page of campaigns. Pass the NextCursor of the previous
// page as cursor, or "" for the first page. A limit of 0 uses the platform default.
func (c *Client) Campaigns(ctx context.Context, cursor string, limit int) (CampaignPage, error) {
	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	path := "/campaigns"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var page CampaignPage
	if err := c.get(ctx, path, &page); err != nil {
		return CampaignPage{}, fmt.Errorf("list campaigns: %w", err)
	}
	return page, nil
}
