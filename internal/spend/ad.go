package spend

// AdKey identifies an ad. Ad IDs are only assumed to be unique within their ad
// group.
type AdKey struct {
	AdGroup AdGroupKey
	ID      string
}

// Ad is the current configuration of a single ad. It has no budget of its own;
// its spend counts against the budgets of its ad group and campaign.
type Ad struct {
	Key    AdKey
	Name   string
	Status Status
	// Schedule lies within the schedule of the ad group.
	Schedule Schedule
}

// Active reports whether the ad itself is enabled. It can only spend if its ad
// group and campaign are active too.
func (a Ad) Active() bool {
	return a.Status == StatusActive
}
