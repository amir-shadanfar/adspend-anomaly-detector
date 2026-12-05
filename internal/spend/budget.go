package spend

import "time"

// Budget is a spending limit, given either as a daily amount or as a lifetime
// amount to be spent between two dates.
type Budget struct {
	Daily    Micros
	Lifetime Micros
	Start    time.Time // first day of a lifetime budget
	End      time.Time // last day of a lifetime budget, inclusive
}

// PerDay returns the amount that may be spent per day. A daily amount takes
// precedence; otherwise the lifetime amount is spread evenly over its days,
// rounded down to whole micros. The second result is false if the values needed
// are missing or the end date is before the start date.
func (b Budget) PerDay() (Micros, bool) {
	if b.Daily > 0 {
		return b.Daily, true
	}
	if b.Lifetime <= 0 || b.Start.IsZero() || b.End.IsZero() {
		return 0, false
	}
	days := countDays(b.Start, b.End)
	if days < 1 {
		return 0, false
	}
	return b.Lifetime / Micros(days), true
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
