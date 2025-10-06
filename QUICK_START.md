# Quick Start Guide

## Getting Started

### 1. Build the Docker image

```bash
docker build -t stress-test .
```

### 2. Run a test

```bash
docker run -v $(pwd):/output stress-test --url=http://google.com --requests=1000 --concurrency=10
```

**Note:** The `-v $(pwd):/output` mounts your current directory so the `report.txt` file is saved to your machine.

## Practical Examples

### Light test (100 requests, 5 workers)
```bash
docker run -v $(pwd):/output stress-test --url=https://jsonplaceholder.typicode.com/posts/1 --requests=100 --concurrency=5
```

### Medium test (1000 requests, 10 workers)
```bash
docker run -v $(pwd):/output stress-test --url=http://example.com --requests=1000 --concurrency=10
```

### Intensive test (10000 requests, 100 workers)
```bash
docker run -v $(pwd):/output stress-test --url=http://example.com --requests=10000 --concurrency=100
```

### Sequential test (no concurrency)
```bash
docker run -v $(pwd):/output stress-test --url=http://example.com --requests=50 --concurrency=1
```

## Testing Different Endpoints

### Endpoint that returns 200
```bash
docker run -v $(pwd):/output stress-test --url=https://httpbin.org/status/200 --requests=50 --concurrency=5
```

### Endpoint that returns 404
```bash
docker run -v $(pwd):/output stress-test --url=https://httpbin.org/status/404 --requests=50 --concurrency=5
```

### Endpoint that returns 500
```bash
docker run -v $(pwd):/output stress-test --url=https://httpbin.org/status/500 --requests=50 --concurrency=5
```

### Endpoint with delay (simulates latency)
```bash
docker run -v $(pwd):/output stress-test --url=https://httpbin.org/delay/1 --requests=20 --concurrency=5
```

## Interpreting the Report

```
========================================
           TEST REPORT
========================================

Total execution time: 2.55s            ← Total test duration
Total requests made: 30                ← Number of requests made
Requests with status 200: 30           ← Successful requests

HTTP status code distribution:
  Status 200: 30 requests              ← Breakdown by HTTP code
  Status 404: 5 requests
  Status 500: 2 requests

========================================
```

## Usage Tips

1. **Concurrency**: Start with low values (5-10) and increase gradually
2. **Requests**: For initial tests, use 100-1000 requests
3. **Timeout**: Each request has a 30-second timeout
4. **Performance**: Higher concurrency will use more system resources

## Troubleshooting

### Error: "connection refused"
- Check if the URL is accessible
- Test the URL in a browser first

### Error: "timeout"
- The URL may be slow or unavailable
- Reduce concurrency to avoid overload

### Many errors in the report
- The service may not be supporting the load
- Reduce requests or concurrency