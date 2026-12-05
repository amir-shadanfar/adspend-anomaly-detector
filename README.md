# adspend-anomaly-detector

[![CI](https://github.com/amir-shadanfar/adspend-anomaly-detector/actions/workflows/ci.yml/badge.svg)](https://github.com/amir-shadanfar/adspend-anomaly-detector/actions/workflows/ci.yml)

Concurrent ad-spend anomaly detection in Go: rate-limited fan-out to ad platforms, spend history in Postgres and budget pacing alerts.

> **Status:** early development. The project layout and tooling are in place; the features described below are being built. See the [roadmap](#roadmap).

## Problem

Advertising campaigns spend money continuously across several platforms. A misconfigured bid or budget can burn through a day's budget in an hour. The detector periodically collects spend data from every platform, compares it with what is expected and alerts when a campaign drifts.

The platforms are simulated by a mock server that is part of this repository.

## Design

```mermaid
flowchart LR
    S[Scheduler] --> F[Fetcher<br/>worker pool, rate limits,<br/>retries, circuit breakers]
    F <--> M[Mock ad platforms]
    F --> DB[(Postgres)]
    DB --> D[Detector<br/>budget pacing, baseline]
    D --> A[Alerter<br/>webhook, Slack]
```

The workload is I/O-bound fan-out: many slow network calls that must respect per-platform limits and finish before the next run starts. In Go this fits in a single process, with goroutines for concurrency, shared rate limiters, bounded parallelism and one `context` deadline covering the whole run.

## Getting started

Requirements:

- Go 1.27 or newer
- [golangci-lint](https://golangci-lint.run) v2, for linting
- `make`

```bash
make build            # build all commands into bin/
make test             # run tests with the race detector
make check            # lint, test and build
make run-detector     # run the detector
make run-mockplatform # run the mock ad platform server
```

At this stage the detector only logs its name and version, then exits.

### Mock platform

The mock server listens on `localhost:8080`:

| Endpoint | Response |
|---|---|
| `GET /healthz` | `ok` |
| `GET /version` | build version |
| `GET /campaigns` | one page of campaigns as JSON |

`/campaigns` accepts `limit` (1 to 100, default 50) and `cursor`, the `next_cursor` value of the previous page. The last page has no `next_cursor`.

```bash
curl "http://localhost:8080/campaigns?limit=2"
curl "http://localhost:8080/campaigns?limit=2&cursor=c-2"
```

## Project layout

```
cmd/
  detector/       main service
  mockplatform/   simulated ad platform APIs
internal/         packages private to this module
```

## Roadmap

- [x] Project skeleton, linting and CI
- [ ] Mock ad platform server with pagination, latency, rate limits and errors
- [ ] Platform client and table-driven tests
- [ ] Scheduler, worker pool, rate limiting, retries with jitter, circuit breakers, graceful shutdown
- [ ] Postgres storage with batch writes and daily partitions
- [ ] Anomaly detection and deduplicated alerts
- [ ] Prometheus metrics, pprof and Docker Compose
- [ ] Benchmarks and load test report

## License

[MIT](LICENSE)
