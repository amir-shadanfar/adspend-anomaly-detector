// Command detector fetches campaign spend from ad platforms and raises
// alerts on anomalies.
package main

import (
	"log/slog"
	"os"

	"github.com/amir-shadanfar/adspend-anomaly-detector/internal/buildinfo"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "service", "detector", "version", buildinfo.Version())
}
