package main

import (
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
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

// newDelay returns a function that gives a random duration from 0 up to and
// including longest. The same seed gives the same sequence. It is safe for
// concurrent use. A longest of 0 or less always gives 0.
func newDelay(seed uint64, longest time.Duration) func() time.Duration {
	var mu sync.Mutex // guards random
	random := rand.New(rand.NewPCG(seed, 0))

	return func() time.Duration {
		if longest <= 0 {
			return 0
		}
		mu.Lock()
		defer mu.Unlock()
		return time.Duration(random.Int64N(int64(longest) + 1))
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

// withServerError wraps next with a simulated server failure. When failing
// reports true, the request is answered with 500 and next is not called.
func withServerError(next http.Handler, failing func() bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing() {
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// withLatency wraps next with a simulated slow platform: it waits for the
// duration returned by delay before calling next. If the request is cancelled
// while waiting, for example because the client gave up, next is not called.
func withLatency(next http.Handler, delay func() time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(delay()):
			next.ServeHTTP(w, r)
		case <-r.Context().Done():
			// Nobody is waiting for a response.
		}
	})
}
