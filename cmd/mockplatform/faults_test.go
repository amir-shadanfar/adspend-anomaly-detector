package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestWithRateLimit(t *testing.T) {
	tests := []struct {
		name           string
		limited        bool
		wantStatus     int
		wantRetryAfter string
		wantCalled     bool
	}{
		{name: "allowed", limited: false, wantStatus: http.StatusOK, wantCalled: true},
		{name: "limited", limited: true, wantStatus: http.StatusTooManyRequests, wantRetryAfter: "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
			handler := withRateLimit(next, func() bool { return tt.limited })
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns", nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if got := recorder.Header().Get("Retry-After"); got != tt.wantRetryAfter {
				t.Errorf("Retry-After = %q, want %q", got, tt.wantRetryAfter)
			}
			if called != tt.wantCalled {
				t.Errorf("next called = %t, want %t", called, tt.wantCalled)
			}
		})
	}
}

func TestWithServerError(t *testing.T) {
	tests := []struct {
		name       string
		failing    bool
		wantStatus int
		wantCalled bool
	}{
		{name: "healthy", failing: false, wantStatus: http.StatusOK, wantCalled: true},
		{name: "failing", failing: true, wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
			handler := withServerError(next, func() bool { return tt.failing })
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns", nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
			if called != tt.wantCalled {
				t.Errorf("next called = %t, want %t", called, tt.wantCalled)
			}
		})
	}
}

func TestWithLatency(t *testing.T) {
	tests := []struct {
		name       string
		delay      time.Duration
		cancelled  bool
		wantCalled bool
	}{
		{name: "waits, then calls next", delay: 10 * time.Millisecond, wantCalled: true},
		{name: "client gave up", delay: time.Hour, cancelled: true, wantCalled: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tt.cancelled {
				cancel()
			}
			called := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })
			handler := withLatency(next, func() time.Duration { return tt.delay })
			start := time.Now()

			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/campaigns", nil))

			if called != tt.wantCalled {
				t.Errorf("next called = %t, want %t", called, tt.wantCalled)
			}
			if elapsed := time.Since(start); tt.wantCalled && elapsed < tt.delay {
				t.Errorf("returned after %v, want at least %v", elapsed, tt.delay)
			}
		})
	}
}

// answers calls chance n times and collects the results.
func answers(chance func() bool, n int) []bool {
	got := make([]bool, n)
	for i := range got {
		got[i] = chance()
	}
	return got
}

func TestNewChance(t *testing.T) {
	tests := []struct {
		name        string
		probability float64
		want        bool
	}{
		{name: "never", probability: 0, want: false},
		{name: "always", probability: 1, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i, got := range answers(newChance(1, tt.probability), 100) {
				if got != tt.want {
					t.Fatalf("answer %d = %t, want %t", i, got, tt.want)
				}
			}
		})
	}
}

func TestNewChanceRepeatsWithTheSameSeed(t *testing.T) {
	first := answers(newChance(42, 0.5), 100)
	second := answers(newChance(42, 0.5), 100)

	if !slices.Equal(first, second) {
		t.Errorf("same seed gave different answers:\n%v\n%v", first, second)
	}
}

// The race detector (go test -race) fails this test if the random source is
// used without the lock.
func TestNewChanceConcurrentUse(_ *testing.T) {
	chance := newChance(1, 0.5)

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { answers(chance, 100) })
	}
	wg.Wait()
}

func TestNewDelay(t *testing.T) {
	tests := []struct {
		name    string
		longest time.Duration
	}{
		{name: "no delay", longest: 0},
		{name: "negative max", longest: -time.Second},
		{name: "up to 50ms", longest: 50 * time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			delay := newDelay(1, tt.longest)
			upper := max(tt.longest, 0)

			for range 1000 {
				if got := delay(); got < 0 || got > upper {
					t.Fatalf("delay = %v, want between 0 and %v", got, upper)
				}
			}
		})
	}
}

func TestNewDelayRepeatsWithTheSameSeed(t *testing.T) {
	first, second := newDelay(42, time.Second), newDelay(42, time.Second)

	for i := range 100 {
		if a, b := first(), second(); a != b {
			t.Fatalf("call %d: %v != %v", i, a, b)
		}
	}
}

func TestNewDelayConcurrentUse(_ *testing.T) {
	delay := newDelay(1, time.Second)

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 100 {
				delay()
			}
		})
	}
	wg.Wait()
}

func TestFaultSettingsValidate(t *testing.T) {
	tests := []struct {
		name     string
		settings faultSettings
		wantErr  bool
	}{
		{name: "zero value", settings: faultSettings{}},
		{name: "all set", settings: faultSettings{rateLimit: 0.2, errorRate: 1, maxLatency: time.Second}},
		{name: "rate limit above 1", settings: faultSettings{rateLimit: 20}, wantErr: true},
		{name: "negative error rate", settings: faultSettings{errorRate: -0.1}, wantErr: true},
		{name: "negative latency", settings: faultSettings{maxLatency: -time.Second}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.settings.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, want error: %t", err, tt.wantErr)
			}
		})
	}
}

func TestWithFaults(t *testing.T) {
	tests := []struct {
		name       string
		settings   faultSettings
		wantStatus int
	}{
		{name: "no faults", settings: faultSettings{}, wantStatus: http.StatusOK},
		{name: "always limited", settings: faultSettings{rateLimit: 1}, wantStatus: http.StatusTooManyRequests},
		{name: "always failing", settings: faultSettings{errorRate: 1}, wantStatus: http.StatusInternalServerError},
		{name: "limited wins over failing", settings: faultSettings{rateLimit: 1, errorRate: 1}, wantStatus: http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
			handler := withFaults(next, tt.settings)
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns", nil))

			if recorder.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}
