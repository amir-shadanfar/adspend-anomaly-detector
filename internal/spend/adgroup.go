package spend

// AdGroupKey identifies an ad group. Ad group IDs are only assumed to be unique
// within their campaign.
type AdGroupKey struct {
	Campaign CampaignKey
	ID       string
}

// AdGroup is the current configuration of a group of ads within a campaign.
type AdGroup struct {
	Key    AdGroupKey
	Name   string
	Status Status
	// Schedule lies within the schedule of the campaign.
	Schedule Schedule
	// Budget limits this ad group only. The campaign budget still applies
	// to all of its ad groups together.
	Budget Budget
}

// Active reports whether the ad group itself is enabled. It can only spend if
// its campaign is active too.
func (g AdGroup) Active() bool {
	return g.Status == StatusActive
}
