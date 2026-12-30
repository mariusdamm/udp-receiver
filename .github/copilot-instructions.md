# Repository Instructions

## Build and run

- This is a Go module (`github.com/mariusdamm/udp-receiver`) using Go 1.27.5.
- Format code with `gofmt -w <files>` or `gofmt -w ./...` (the latter may only recurse over package directories in practice).
- Build the executable with `go build ./cmd/udp-receiver`.
- Run the executable with `go run ./cmd/udp-receiver`.
- The process requires all of these environment variables at startup:
  - `RECEIVE_PORT`
  - `METRICS_SERVER_PORT`
  - `KAFKA_TOPIC`
  - `KAFKA_ADDRESS`
- Download modules and populate `go.sum` with `go mod tidy`.

## Tests and checks

- No test suite or test files are currently present.
- Run all discovered tests with `go test ./...`.
- Run a package's tests with `go test ./internal/io` or `go test ./internal/config`.
- Run one named test with `go test ./path/to/package -run 'TestName'`; use `-run 'TestName/subtest'` for a subtest.
- Run package and dependency vet checks with `go vet ./...`.
- There is no configured linter or CI workflow yet.

## Architecture

- `cmd/udp-receiver/main.go` is the executable entry point. It parses environment variables into `config.Config` and exits on configuration errors.
- `internal/config/config.go` defines the application's required runtime settings. Required variables are declared with `caarlos0/env` struct tags.
- `internal/io/udp-server.go` contains the UDP listener helper. `SetupUdpServer` resolves a UDP address and opens a `net.UDPConn`; callers receive the connection or an error.
- The module currently stops at configuration parsing in `main`; the UDP server and Kafka integration are not yet wired into startup.

## Key conventions

- Keep runtime configuration in `internal/config.Config` and use `env:"NAME,required"` tags for environment-backed settings.
- Keep package boundaries consistent with Go's internal-package layout: executable wiring under `cmd/udp-receiver`, reusable implementation under `internal`.
- Preserve returned errors from I/O setup helpers and let the entry point decide how to report fatal startup failures.
- Existing network setup is in `internal/io` and accepts a server address as a string, so configuration is converted to addresses at the call boundary.
