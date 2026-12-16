package platform

import "fmt"

// StatusError is returned when the platform answers with a status other than 200.
// Use errors.As to read the status code, for example to retry on 429 or 5xx.
type StatusError struct {
	Path       string
	StatusCode int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("get %s: unexpected status %d", e.Path, e.StatusCode)
}
