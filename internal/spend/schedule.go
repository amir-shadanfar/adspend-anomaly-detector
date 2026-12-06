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

// Within reports whether s lies inside outer: it does not start before outer
// starts and, if outer has an end date, ends on or before it. A schedule
// without an end date is not within one that has an end date. If either start
// date is missing, it cannot be told, so the answer is false.
func (s Schedule) Within(outer Schedule) bool {
	if s.Start.IsZero() || outer.Start.IsZero() {
		return false
	}
	if calendarDay(s.Start).Before(calendarDay(outer.Start)) {
		return false
	}
	if outer.End.IsZero() {
		return true
	}
	if s.End.IsZero() {
		return false
	}
	return !calendarDay(s.End).After(calendarDay(outer.End))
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
