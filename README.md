# Concurrent URL Health Checker

## 1. Project Overview

The **Concurrent URL Health Checker** is a command-line application developed using Go. It checks the availability of multiple URLs concurrently using goroutines and a worker pool.

The application reads URLs from an input file, sends HTTP requests, handles request timeouts, and displays individual results along with a final summary and total execution time.

The project also includes additional concurrency implementations, benchmarking, and graceful cancellation as bonus features.

## 2. Key Features

- Reads URLs from a text file, with one URL per line.
- Uses a configurable worker pool to process URLs concurrently.
- Applies a 3-second timeout to each HTTP request using Go's `context` package.
- Handles and wraps request errors with the corresponding URL.
- Identifies request timeouts using `errors.Is`.
- Displays individual URL results and response durations.
- Provides a summary of successful, failed, timed-out, and cancelled requests.
- Supports graceful interruption using Ctrl+C.
- Includes an alternative concurrency implementation using `errgroup.SetLimit`.
- Includes benchmarks comparing the worker-pool and errgroup implementations.
- Includes table-driven tests and cancellation tests.
- Supports race detection using Go's race detector.

## 3. Technologies and Packages Used

The core URL checker uses Go's standard library. The errgroup bonus feature uses the external `golang.org/x/sync` package.

| Package | Purpose |
|---|---|
| `net/http` | Sends HTTP requests |
| `context` | Controls request timeouts and cancellation |
| `sync` | Manages goroutines using `WaitGroup` and `Mutex` |
| `flag` | Handles command-line arguments |
| `bufio` | Reads URLs from the input file |
| `errors` | Identifies timeout and cancellation errors |
| `fmt` | Formats output and error messages |
| `time` | Measures request duration and total execution time |
| `os/signal` | Handles Ctrl+C interruption |
| `testing` | Implements automated tests and benchmarks |
| `net/http/httptest` | Creates test HTTP servers |
| `golang.org/x/sync/errgroup` | Implements the alternative concurrency approach using `SetLimit` |

## 4. Project Structure

```text
urlcheck/
|
|-- main.go
|-- checker.go
|-- checker_test.go
|-- checker_benchmark_test.go
|-- urls.txt
|-- go.mod
|-- go.sum
|-- README.md
```

- **main.go:** Handles command-line arguments, reads URLs from the file, runs the checker, and displays the results.
- **checker.go:** Contains the URL-checking logic, worker-pool implementation, and errgroup implementation.
- **checker_test.go:** Contains table-driven tests for individual URL checks, concurrent processing, and cancellation.
- **checker_benchmark_test.go:** Contains benchmarks comparing the worker-pool and errgroup implementations.
- **urls.txt:** Contains the URLs to be checked.
- **go.mod:** Defines the Go module and its dependency.
- **go.sum:** Stores dependency checksum information.
- **README.md:** Provides project documentation and instructions.

## 5. How It Works

1. The application accepts the input file path and worker count through command-line flags.
2. It reads the URLs from the specified file.
3. A worker pool is created using goroutines and channels.
4. Each worker processes URLs and performs HTTP requests.
5. Every request uses a context with a 3-second timeout.
6. Errors are wrapped with the corresponding URL and can be identified using `errors.Is`.
7. Results are collected and displayed, including the URL, status, and response duration.
8. The application prints a final summary and the total execution time.

## 6. Running the Application

**Prerequisite:** Go must be installed on the system.

Open a terminal in the project directory and run:

**Run with default settings:**

```bash
go run .
```

The default input file is `urls.txt`, and the default worker count is 4.

**Specify the input file and worker count:**

```bash
go run . -file urls.txt -workers 2
```

**Available command-line flags:**

| Flag | Description | Default |
|---|---|---|
| `-file` | Path to the file containing URLs | `urls.txt` |
| `-workers` | Number of concurrent workers | `4` |

## 7. Bonus Features

### 7.1 Alternative Concurrency Using errgroup

The project includes an alternative implementation using `errgroup.SetLimit` from `golang.org/x/sync/errgroup`.

This implementation limits the number of concurrently running goroutines according to the configured worker count.

It provides another approach to managing concurrent URL checks alongside the original worker-pool implementation.

### 7.2 Benchmarking

A benchmark compares the performance of the original worker pool and the errgroup implementation.

Run the benchmark using:

```bash
go test -run '^$' -bench=BenchmarkCheckURLs -benchmem
```

The benchmark reports execution time, memory allocation, and allocation count for both implementations.

### 7.3 Graceful Cancellation

The application supports graceful interruption using Ctrl+C.

It uses `signal.NotifyContext` to detect interrupt signals and cancel ongoing HTTP requests.

The worker pool stops scheduling additional URLs after cancellation, and the application displays cancelled requests separately in the final summary.

## 8. Testing and Verification

The project includes table-driven tests covering:

- Successful HTTP requests.
- Invalid URL handling.
- Request timeout handling.
- Concurrent URL processing using multiple workers.
- Errgroup-based concurrent processing.
- Cancellation behaviour for both concurrency implementations.

**Run the tests:**

```bash
go test -count=1 ./...
```

**Run the tests with the race detector:**

```bash
go test -race -count=1 ./...
```

**Check code quality:**

```bash
go vet ./...
```

**Format the Go source files:**

```bash
gofmt -w .
```

## 9. Worker Count Selection

The default worker count is set to **4** to allow multiple URLs to be checked concurrently while keeping the number of simultaneous requests manageable.

The worker count can be changed using the `-workers` flag depending on the number of URLs and available system resources.

## 10. Conclusion

This project demonstrates Go concurrency through goroutines, channels, and worker pools. It also implements context-based request timeouts, error handling, command-line arguments, automated testing, and race detection.

The additional implementations demonstrate alternative concurrency management using errgroup, performance benchmarking, and graceful cancellation.

The project provides a practical demonstration of concurrent HTTP requests and Go's concurrency features.
