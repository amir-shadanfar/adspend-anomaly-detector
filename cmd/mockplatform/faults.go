package main

import "net/http"

// withRateLimit wraps next with a simulated rate limit. When limited reports
// true, the request is answered with 429 and a Retry-After header, and next is
// not called.
func withRateLimit(next http.Handler, limited func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limited() {
			w.Header().Set("Retry-After", "1") // seconds
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
