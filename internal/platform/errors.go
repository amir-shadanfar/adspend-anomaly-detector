package platform

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// StatusError is returned when the platform answers with a status other than 200.
// Use errors.As to read the status code, for example to retry on 429 or 5xx.
type StatusError struct {
	Path       string
	StatusCode int
	// RetryAfter is how long the platform asks the caller to wait, 0 if it did not say.
	RetryAfter time.Duration
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("get %s: unexpected status %d", e.Path, e.StatusCode)
}

// parseRetryAfter reads a Retry-After header, which is either a number of seconds
// or an HTTP date. A date is measured from now. It returns 0 for a missing,
// invalid, negative or past value.
func parseRetryAfter(header string, now time.Time) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil {
		return max(time.Duration(seconds)*time.Second, 0)
	}
	if date, err := http.ParseTime(header); err == nil {
		return max(date.Sub(now), 0)
	}
	return 0
}
