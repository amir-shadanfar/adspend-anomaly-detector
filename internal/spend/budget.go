package spend

// Budget is a spending limit, given either as a daily amount or as a lifetime
// amount to be spent over the schedule of whatever the budget belongs to.
type Budget struct {
	Daily    Micros
	Lifetime Micros
}

// PerDay returns the amount that may be spent per day. A daily amount takes
// precedence; otherwise the lifetime amount is spread evenly over the days of
// schedule, rounded down to whole micros. The second result is false if the
// values needed are missing or the schedule has no valid day count.
func (b Budget) PerDay(schedule Schedule) (Micros, bool) {
	if b.Daily > 0 {
		return b.Daily, true
	}
	if b.Lifetime <= 0 {
		return 0, false
	}
	days, ok := schedule.Days()
	if !ok {
		return 0, false
	}
	return b.Lifetime / Micros(days), true
}
