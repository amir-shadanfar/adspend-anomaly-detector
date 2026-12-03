// Command mockplatform serves simulated ad platform APIs for local
// development and load testing.
package main

import (
	"log/slog"
	"os"

	"github.com/amir-shadanfar/adspend-anomaly-detector/internal/buildinfo"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "service", "mockplatform", "version", buildinfo.Version())
}
