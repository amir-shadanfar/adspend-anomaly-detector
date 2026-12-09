package main

import (
	"fmt"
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

// faultSettings controls which failures the mock platform simulates. The zero
// value simulates none.
type faultSettings struct {
	rateLimit  float64       // probability of a 429 response, 0 to 1
	errorRate  float64       // probability of a 500 response, 0 to 1
	maxLatency time.Duration // longest added delay
	seed       uint64        // makes the failures repeatable
}

// validate reports whether the settings make sense.
func (s faultSettings) validate() error {
	if s.rateLimit < 0 || s.rateLimit > 1 {
		return fmt.Errorf("rate limit %v is not between 0 and 1", s.rateLimit)
	}
	if s.errorRate < 0 || s.errorRate > 1 {
		return fmt.Errorf("error rate %v is not between 0 and 1", s.errorRate)
	}
	if s.maxLatency < 0 {
		return fmt.Errorf("max latency %v is negative", s.maxLatency)
	}
	return nil
}

// withFaults wraps next with all simulated failures. The rate limit is the
// outermost layer, so a limited request costs nothing, as on a real platform.
// Each decision gets its own seed so that they are independent.
func withFaults(next http.Handler, s faultSettings) http.Handler {
	handler := withLatency(next, newDelay(s.seed, s.maxLatency))
	handler = withServerError(handler, newChance(s.seed+1, s.errorRate))
	return withRateLimit(handler, newChance(s.seed+2, s.rateLimit))
}
