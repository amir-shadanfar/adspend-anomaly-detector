package spend

import "time"

// Platform identifies an ad platform.
type Platform string

// Status is the delivery state of a campaign, ad group or ad.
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
	Key      CampaignKey
	Name     string
	Status   Status
	Currency string // ISO 4217 code, for example "EUR"
	Budget   Budget
}

// Active reports whether the campaign is currently allowed to spend.
func (c Campaign) Active() bool {
	return c.Status == StatusActive
}

// ExcessAdGroupBudget returns by how much the per-day budgets of the campaign's
// active ad groups together exceed the per-day budget of the campaign, or zero
// if they fit. Paused ad groups and ad groups of other campaigns are ignored.
// The second result is false if one of the budgets involved cannot be
// calculated.
func (c Campaign) ExcessAdGroupBudget(groups []AdGroup) (Micros, bool) {
	limit, ok := c.Budget.PerDay()
	if !ok {
		return 0, false
	}
	var total Micros
	for _, g := range groups {
		if g.Key.Campaign != c.Key || !g.Active() {
			continue
		}
		perDay, ok := g.Budget.PerDay()
		if !ok {
			return 0, false
		}
		total += perDay
	}
	return max(total-limit, 0), true
}

// CanActivate reports whether the candidate ad group can be activated without
// the active ad groups exceeding the campaign budget. groups may include the
// candidate. The result is false if the candidate belongs to another campaign or
// a budget involved cannot be calculated.
func (c Campaign) CanActivate(candidate AdGroup, groups []AdGroup) bool {
	if candidate.Key.Campaign != c.Key {
		return false
	}
	candidate.Status = StatusActive // changes only this copy
	after := []AdGroup{candidate}
	for _, g := range groups {
		if g.Key != candidate.Key {
			after = append(after, g)
		}
	}
	excess, ok := c.ExcessAdGroupBudget(after)
	return ok && excess == 0
}

// Snapshot is the spend of a campaign as observed at one moment.
type Snapshot struct {
	Campaign   CampaignKey
	Spend      Micros // total spent so far on the day of CapturedAt
	CapturedAt time.Time
}
