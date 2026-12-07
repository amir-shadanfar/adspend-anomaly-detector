package main

import (
	"math/rand/v2"
	"net/http"
	"sync"
)

// newChance returns a function that reports true with the given probability,
// from 0 (never) to 1 (always). The same seed gives the same sequence of
// answers. It is safe for concurrent use.
func newChance(seed uint64, probability float64) func() bool {
	var mu sync.Mutex // guards random
	random := rand.New(rand.NewPCG(seed, 0))

	return func() bool {
		mu.Lock()
		defer mu.Unlock()
		return random.Float64() < probability // Float64 is in [0, 1)
	}
}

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
