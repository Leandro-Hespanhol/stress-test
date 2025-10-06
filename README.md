# Stress Test - Load Testing System

CLI system developed in Go to perform load tests on web services.

## TLDR 

```bash
docker build -t stress-test .
```

```bash
# For AMD64 (Intel/AMD)
docker buildx build --platform linux/amd64 --build-arg TARGETARCH=amd64 -t stress-test .

# For ARM64 (Apple Silicon M1/M2/M3)
docker buildx build --platform linux/arm64 --build-arg TARGETARCH=arm64 -t stress-test .
```

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Features

- Execution of multiple concurrent HTTP requests
- Configurable concurrency control
- Detailed report generation with metrics
- Multi-architecture support via Docker

## Parameters

- `--url`: URL of the service to be tested (required)
- `--requests`: Total number of requests (required)
- `--concurrency`: Number of simultaneous calls (default: 1)

## Usage

### Running with Docker

#### 1. Build the image

**Default build (host architecture):**

```bash
docker build -t stress-test .
```

**Build for specific architecture (using buildx):**

```bash
# For AMD64 (Intel/AMD)
docker buildx build --platform linux/amd64 --build-arg TARGETARCH=amd64 -t stress-test .

# For ARM64 (Apple Silicon M1/M2/M3)
docker buildx build --platform linux/arm64 --build-arg TARGETARCH=arm64 -t stress-test .
```

**Multi-architecture build (buildx):**

```bash
docker buildx build --platform linux/amd64,linux/arm64 -t stress-test .
```

> **Note**: The Dockerfile is configured to work with both the legacy builder and buildx, ensuring compatibility with different processors (Intel/AMD and Apple Silicon).

#### 2. Running the test

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

Additional examples:

```bash
# Simple test with 100 requests and 5 concurrent workers
docker run stress-test --url=https://jsonplaceholder.typicode.com/posts/1 --requests=100 --concurrency=5

# Intensive test with 10000 requests and 100 workers
docker run stress-test --url=http://example.com --requests=10000 --concurrency=100
```

### Running locally (without Docker)

#### 1. Build

```bash
go build -o stress-test main.go
```

#### 2. Execute

```bash
./stress-test --url=http://google.com --requests=1000 --concurrency=10
```

## Generated Report

The system generates a report file named `report.txt` containing:

- **Test Date**: Timestamp of when the test was executed
- **Target URL**: The URL that was tested
- **Total execution time**: Complete duration of the test
- **Total requests made**: Number of requests executed
- **Requests with status 200**: Number of successful requests
- **HTTP status code distribution**: Count of each status code received (200, 404, 500, etc.)
- **Requests with errors**: Number of failed requests (timeout, connection refused, etc.)

### Example report.txt:

```
========================================
           TEST REPORT
========================================

Test Date: 2025-10-05 20:40:24
Target URL: http://google.com

Total execution time: 1.876943166s
Total requests made: 50
Requests with status 200: 50

HTTP status code distribution:
  Status 200: 50 requests

========================================
```

### Accessing the Report File

**When running locally:**
The `report.txt` file will be created in the current directory.

**When running with Docker:**
Mount a volume to access the report file:
```bash
docker run -v $(pwd):/output stress-test --url=http://google.com --requests=1000 --concurrency=10
```
The report will be saved to `report.txt` in your current directory.

## Requirements

- Go 1.21+ (for local execution)
- Docker (for container execution)

## Architecture

The system uses:

- **Goroutines**: For concurrent request execution
- **Channels**: For communication between goroutines and result collection
- **Semaphore pattern**: To control concurrency level
- **WaitGroup**: For goroutine synchronization

## Multi-Architecture Support

The Dockerfile uses multi-stage build with support for different architectures through the `BUILDPLATFORM`, `TARGETOS` and `TARGETARCH` variables. This allows the image to run on:

- AMD64 (Intel/AMD)
- ARM64 (Apple Silicon M1/M2/M3, Raspberry Pi, etc.)
- Other architectures supported by Go

## License

MIT