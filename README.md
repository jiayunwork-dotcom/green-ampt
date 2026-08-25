# green-ampt

green-ampt is a Go Green-Ampt ponded infiltration calculator. It solves the
implicit cumulative infiltration equation
`F - psi*dtheta*ln(1+F/(psi*dtheta)) = Ks*t`, then returns the infiltration
rate `f = Ks*(1 + psi*dtheta/F)`. The service also computes ponding time under
constant rainfall supply, supports cancellation for long solves, and exposes
the same calculations through HTTP JSON endpoints and CLI subcommands. There
is no web page.

## Usage

Run the HTTP server:

```bash
go run . serve -addr :8080
```

Evaluate from the command line:

```bash
go run . infil -ks 6.94e-6 -psi 0.11 -dtheta 0.25 -t 3600
go run . pond -ks 6.94e-6 -psi 0.11 -dtheta 0.25 -i 2e-5
```

Run the loam scenario:

```bash
go run . example -file example/loam.json
```

The loam example uses `Ks = 6.94e-6 m/s`, `psi = 0.11 m`,
`dtheta = 0.25`, and one hour of ponding. The cumulative infiltration F is
greater than `Ks*t` because the suction term adds capacity.

## HTTP API

```text
POST /api/infil      {"ks":6.94e-6,"psi":0.11,"dtheta":0.25,"t":3600}
POST /api/pond-time  {"ks":6.94e-6,"psi":0.11,"dtheta":0.25,"i":2e-5}
GET  /health
```

Invalid soil parameters, negative time, and non-finite values return an error
body with HTTP 400.

## Code Layout

```text
internal/infil     implicit solve, rate, ponding, series
internal/verify    residual checks, tables, scans, parameter comparisons
internal/soil      common soil catalog and parameter helpers
internal/server    HTTP handlers and JSON responses
internal/cli       subcommand parsing and terminal output
example/           offline scenario JSON files
```

## Build and Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

The Dockerfile builds the server binary and starts it on port 8080.
