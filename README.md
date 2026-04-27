# Go Load Test CLI

## Description

This project implements a Go CLI to run load tests against HTTP endpoints.

Required parameters:

- `--url`: target service URL.
- `--requests`: total number of requests to execute.
- `--concurrency`: number of concurrent workers.

At the end of the run, the application prints a report with:

- Total execution time.
- Total requests executed.
- Number of HTTP `200` responses.
- Distribution of other HTTP status codes (`404`, `500`, etc.).
- Number of transport/network failures (when they happen).

## Structure

- `cmd/stress-test`: CLI bootstrap.
- `internal/loadtest`: concurrent execution logic and result aggregation.
- `internal/output`: report formatting and output.

## Run Locally

1. Download dependencies:

```bash
go mod tidy
```

2. Run the test:

```bash
go run ./cmd/stress-test --url=https://google.com --requests=1000 --concurrency=10
```

## Build and Run with Docker

1. Build the image:

```bash
docker build -t go-stress-test .
```

2. Run the CLI in the container:

```bash
docker run --rm go-stress-test --url=https://google.com --requests=1000 --concurrency=10
```

## Example Output

```text
=== Load Test Report ===
Total time: 2.134s
Total requests: 1000
Requests with HTTP 200: 997
HTTP status distribution:
- 200: 997
- 404: 2
- 500: 1
```

## Tests

To run automated tests:

```bash
go test ./...
```

---

Repository: <https://github.com/pablorodrigovieira/go-stress-test>
