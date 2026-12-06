package spend

import "time"

// CampaignSnapshot is the spend of a campaign as reported by a platform.
type CampaignSnapshot struct {
	Campaign   CampaignKey
	Spend      Micros    // total spent from the start up to and including Through
	Through    time.Time // last day included in Spend; the current day is not final
	CapturedAt time.Time // when the platform was asked
}

// AdGroupSnapshot is the spend of an ad group as reported by a platform. Ads
// have no spend of their own.
type AdGroupSnapshot struct {
	AdGroup    AdGroupKey
	Spend      Micros    // total spent from the start up to and including Through
	Through    time.Time // last day included in Spend; the current day is not final
	CapturedAt time.Time // when the platform was asked
}
