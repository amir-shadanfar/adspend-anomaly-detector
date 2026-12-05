// Package spend defines the core types shared by the fetcher, storage and
// detector: money amounts, campaigns and spend snapshots.
package spend

import "fmt"

// MicrosPerUnit is the number of micros in one unit of a currency.
const MicrosPerUnit = 1_000_000

// Micros is a money amount in millionths of a currency unit, so 12.50 is
// 12_500_000. Integers keep sums exact, which floating point does not.
// The currency is carried by the owner of the amount.
type Micros int64

// String formats the amount in currency units with six decimal places.
func (m Micros) String() string {
	sign := ""
	abs := uint64(m)
	if m < 0 {
		sign = "-"
		// Negating in uint64 is also correct for math.MinInt64,
		// whose absolute value does not fit in an int64.
		abs = -abs
	}
	return fmt.Sprintf("%s%d.%06d", sign, abs/MicrosPerUnit, abs%MicrosPerUnit)
}
