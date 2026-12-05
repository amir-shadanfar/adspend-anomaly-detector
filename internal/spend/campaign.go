package spend

import "time"

// Platform identifies an ad platform.
type Platform string

// Status is the delivery state of a campaign or ad group.
type Status string

// Delivery states.
const (
	StatusActive Status = "active"
	StatusPaused Status = "paused"
)

// CampaignKey identifies a campaign across platforms. Campaign IDs are only
// unique within one platform. The type is comparable, so it works as a map key.
type CampaignKey struct {
	Platform Platform
	ID       string
}

// Campaign is the current configuration of an advertising campaign.
type Campaign struct {
	Key         CampaignKey
	Name        string
	Status      Status
	Currency    string // ISO 4217 code, for example "EUR"
	DailyBudget Micros
}

// Active reports whether the campaign is currently allowed to spend.
func (c Campaign) Active() bool {
	return c.Status == StatusActive
}

// Snapshot is the spend of a campaign as observed at one moment.
type Snapshot struct {
	Campaign   CampaignKey
	Spend      Micros // total spent so far on the day of CapturedAt
	CapturedAt time.Time
}
