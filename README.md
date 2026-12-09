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
| `GET /campaigns/{id}/adgroups` | one page of the ad groups of a campaign |
| `GET /adgroups/{id}/ads` | one page of the ads of an ad group |
| `GET /campaigns/{id}/spend` | total spend of a campaign |
| `GET /adgroups/{id}/spend` | total spend of an ad group |

The data has three levels, as on most ad platforms: a campaign has many ad groups, and an ad group has many ads. Each of them has a start date and an optional end date, and a child runs within the dates of its parent. An unknown parent ID returns 404.

All three lists are paginated the same way. They accept `limit` (1 to 100, default 50) and `cursor`, the `next_cursor` value of the previous page. The cursor is the ID of the last item seen, and the next page starts after it, so a removed item does not break a client in the middle of a run. The last page has no `next_cursor`. An invalid `limit` returns 400.

Spend is a running total from the start date up to and including the day `through` (`YYYY-MM-DD`, default yesterday, because the current day is not final). It stops growing after the end date. Ads have no spend of their own, and each level reports separately, so the spend of a campaign does not have to equal the sum of its ad groups. The numbers are computed from the dates, so the same request always returns the same answer.

```bash
curl "http://localhost:8080/campaigns?limit=2"
curl "http://localhost:8080/campaigns?limit=2&cursor=c-2"
curl "http://localhost:8080/campaigns/c-2/adgroups?limit=2"
curl "http://localhost:8080/adgroups/g-1/ads"
curl "http://localhost:8080/campaigns/c-1/spend?through=2026-06-04"
```

#### Simulated failures

By default the server never fails. Flags turn on the failures a real platform shows:

| Flag | Effect | Default |
|---|---|---|
| `-rate-limit` | share of requests answered with `429` and `Retry-After: 1` (0 to 1) | `0` |
| `-error-rate` | share of the remaining requests answered with `500` (0 to 1) | `0` |
| `-max-latency` | each remaining request waits a random time up to this long, for example `500ms` | `0` |
| `-seed` | the same seed gives the same sequence of failures | `1` |

```bash
go run ./cmd/mockplatform -rate-limit=0.2 -error-rate=0.1 -max-latency=500ms
# or through make
make run-mockplatform ARGS="-rate-limit=0.2 -error-rate=0.1 -max-latency=500ms"
```

The rate limit is checked first, so a limited request is never slowed down or counted as an error. A request whose client has gone away stops waiting at once. The settings apply to the platform endpoints only; `/healthz` and `/version` always answer normally.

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
