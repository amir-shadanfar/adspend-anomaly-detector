// Command mockplatform serves simulated ad platform APIs for local
// development and load testing.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/amir-shadanfar/adspend-anomaly-detector/internal/buildinfo"
)

const address = "localhost:8080"

func main() {
	var faults faultSettings
	flag.Float64Var(&faults.rateLimit, "rate-limit", 0, "probability of a 429 response, 0 to 1")
	flag.Float64Var(&faults.errorRate, "error-rate", 0, "probability of a 500 response, 0 to 1")
	flag.DurationVar(&faults.maxLatency, "max-latency", 0, "longest delay added to a response, for example 500ms")
	flag.Uint64Var(&faults.seed, "seed", 1, "seed that makes the simulated failures repeatable")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := faults.validate(); err != nil {
		logger.Error("invalid settings", "error", err)
		os.Exit(2)
	}
	logger.Info("starting", "service", "mockplatform", "version", buildinfo.Version(), "address", address,
		"rate_limit", faults.rateLimit, "error_rate", faults.errorRate, "max_latency", faults.maxLatency, "seed", faults.seed)

	// ListenAndServe blocks while the server runs, so it only returns on failure.
	err := http.ListenAndServe(address, newHandler(faults))
	logger.Error("server stopped", "error", err)
	os.Exit(1)
}

// newHandler returns all routes of the mock platform. The simulated failures
// apply to the platform API only, not to the operational endpoints, so a health
// check keeps working while the platform misbehaves.
func newHandler(faults faultSettings) http.Handler {
	platform := http.NewServeMux()
	platform.HandleFunc("GET /campaigns", handleCampaigns)
	platform.HandleFunc("GET /campaigns/{id}/adgroups", handleAdGroups)
	platform.HandleFunc("GET /campaigns/{id}/spend", newSpendHandler(time.Now, campaignSpendByID))
	platform.HandleFunc("GET /adgroups/{id}/spend", newSpendHandler(time.Now, adGroupSpendByID))
	platform.HandleFunc("GET /adgroups/{id}/ads", handleAds)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /version", handleVersion)
	mux.Handle("/", withFaults(platform, faults)) // every other path
	return mux
}

// handleHealth reports that the server is up.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	// A write fails only if the client has gone away, so there is nothing to do.
	_, _ = fmt.Fprintln(w, "ok")
}

// handleVersion reports the build version.
func handleVersion(w http.ResponseWriter, _ *http.Request) {
	_, _ = fmt.Fprintln(w, buildinfo.Version())
}
