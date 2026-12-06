// Command mockplatform serves simulated ad platform APIs for local
// development and load testing.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/amir-shadanfar/adspend-anomaly-detector/internal/buildinfo"
)

const address = "localhost:8080"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "service", "mockplatform", "version", buildinfo.Version(), "address", address)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("GET /version", handleVersion)
	mux.HandleFunc("GET /campaigns", handleCampaigns)
	mux.HandleFunc("GET /campaigns/{id}/adgroups", handleAdGroups)
	mux.HandleFunc("GET /campaigns/{id}/spend", newSpendHandler(time.Now, campaignSpendByID))
	mux.HandleFunc("GET /adgroups/{id}/spend", newSpendHandler(time.Now, adGroupSpendByID))
	mux.HandleFunc("GET /adgroups/{id}/ads", handleAds)

	// ListenAndServe blocks while the server runs, so it only returns on failure.
	err := http.ListenAndServe(address, mux)
	logger.Error("server stopped", "error", err)
	os.Exit(1)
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
