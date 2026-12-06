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

// countDays returns the number of calendar days from start to end, counting
// both. The result is less than 1 if end is on an earlier day than start.
func countDays(start, end time.Time) int {
	return int(calendarDay(end).Sub(calendarDay(start))/(24*time.Hour)) + 1
}

// calendarDay returns midnight UTC on the date of t. Comparing such values
// ignores the time of day and daylight saving changes.
func calendarDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
