package spend

import "time"

// Schedule is the period in which a campaign, ad group or ad may run. Start and
// End are calendar days and both are included. The time of day is ignored.
type Schedule struct {
	Start time.Time
	End   time.Time // zero if there is no end date
}

// Days returns the number of days in the schedule, counting both ends. The
// second result is false if the start or end date is missing, or the end is
// before the start.
func (s Schedule) Days() (int, bool) {
	if s.Start.IsZero() || s.End.IsZero() {
		return 0, false
	}
	days := countDays(s.Start, s.End)
	if days < 1 {
		return 0, false
	}
	return days, true
}
