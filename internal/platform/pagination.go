package platform

import (
	"context"
	"fmt"
)

// AllCampaigns fetches every campaign by following the cursor from page to page.
// pageSize is passed to Campaigns as the limit. If a request fails or ctx is
// cancelled, it stops and returns the error without the pages read so far.
func (c *Client) AllCampaigns(ctx context.Context, pageSize int) ([]Campaign, error) {
	var all []Campaign
	cursor := ""
	for {
		page, err := c.Campaigns(ctx, cursor, pageSize)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Campaigns...)

		if page.NextCursor == "" {
			return all, nil
		}
		// A platform that repeats a cursor would keep this loop running forever.
		if page.NextCursor == cursor {
			return nil, fmt.Errorf("list campaigns: cursor %q did not advance", cursor)
		}
		cursor = page.NextCursor
	}
}
