package platform

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// SpendReport is the spend of one campaign as the platform API returns it.
type SpendReport struct {
	ID          string `json:"id"`
	SpendMicros int64  `json:"spend_micros"`
	Through     string `json:"through"` // YYYY-MM-DD, the last day included
}

// CampaignSpend fetches what the campaign has spent up to and including the day
// through. A zero through lets the platform choose, which is yesterday.
func (c *Client) CampaignSpend(ctx context.Context, id string, through time.Time) (SpendReport, error) {
	path := "/campaigns/" + url.PathEscape(id) + "/spend"
	if !through.IsZero() {
		path += "?" + url.Values{"through": {through.Format(time.DateOnly)}}.Encode()
	}

	var report SpendReport
	if err := c.get(ctx, path, &report); err != nil {
		return SpendReport{}, fmt.Errorf("campaign %s spend: %w", id, err)
	}
	return report, nil
}
