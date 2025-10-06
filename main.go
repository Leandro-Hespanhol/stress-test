package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type Result struct {
	StatusCode int
	Duration   time.Duration
	Error      error
}

type Report struct {
	TotalTime        time.Duration
	TotalRequests    int
	SuccessRequests  int
	StatusCodeCounts map[int]int
	ErrorCount       int
}

func main() {
	// Parse CLI parameters
	url := flag.String("url", "", "URL of the service to be tested")
	requests := flag.Int("requests", 0, "Total number of requests")
	concurrency := flag.Int("concurrency", 1, "Number of simultaneous calls")
	flag.Parse()

	fmt.Printf("Starting load test...\n")
	validateParameters(url, requests, concurrency)

	fmt.Printf("URL: %s\n", *url)
	fmt.Printf("Total requests: %d\n", *requests)
	fmt.Printf("Concurrency: %d\n\n", *concurrency)

	// Execute load test
	report := executeLoadTest(*url, *requests, *concurrency)

	// Write report to file
	err := writeReportToFile(report, *url)
	if err != nil {
		fmt.Printf("Error writing report to file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Test completed! Report saved to: report.txt")
}

func validateParameters(url *string, requests *int, concurrency *int) {
	if *url == "" {
		fmt.Println("Error: --url is required")
		flag.Usage()
		os.Exit(1)
	}

	if *requests <= 0 {
		fmt.Println("Error: --requests must be greater than 0")
		flag.Usage()
		os.Exit(1)
	}

	if *concurrency <= 0 {
		fmt.Println("Error: --concurrency must be greater than 0")
		flag.Usage()
		os.Exit(1)
	}

	if *concurrency > *requests {
		*concurrency = *requests
	}
}

func executeLoadTest(url string, totalRequests int, concurrency int) Report {
	startTime := time.Now()

	results := make(chan Result, totalRequests)
	var wg sync.WaitGroup

	semaphore := make(chan struct{}, concurrency)

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			result := makeRequest(url)
			results <- result
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	report := Report{
		StatusCodeCounts: make(map[int]int),
	}

	for result := range results {
		report.TotalRequests++

		if result.Error != nil {
			report.ErrorCount++
		} else {
			report.StatusCodeCounts[result.StatusCode]++
			if result.StatusCode == http.StatusOK {
				report.SuccessRequests++
			}
		}
	}

	report.TotalTime = time.Since(startTime)

	return report
}

func makeRequest(url string) Result {
	start := time.Now()

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return Result{
			Duration: duration,
			Error:    err,
		}
	}
	defer resp.Body.Close()

	return Result{
		StatusCode: resp.StatusCode,
		Duration:   duration,
	}
}

func writeReportToFile(report Report, url string) error {
	file, err := os.Create("report.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	// Write report header
	file.WriteString("========================================\n")
	file.WriteString("           TEST REPORT\n")
	file.WriteString("========================================\n\n")

	// Write test details
	file.WriteString(fmt.Sprintf("Test Date: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	file.WriteString(fmt.Sprintf("Target URL: %s\n\n", url))

	// Write metrics
	file.WriteString(fmt.Sprintf("Total execution time: %v\n", report.TotalTime))
	file.WriteString(fmt.Sprintf("Total requests made: %d\n", report.TotalRequests))
	file.WriteString(fmt.Sprintf("Requests with status 200: %d\n", report.SuccessRequests))

	if report.ErrorCount > 0 {
		file.WriteString(fmt.Sprintf("Requests with errors: %d\n", report.ErrorCount))
	}

	// Write status code distribution
	file.WriteString("\nHTTP status code distribution:\n")
	if len(report.StatusCodeCounts) == 0 {
		file.WriteString("  No status codes recorded (errors only)\n")
	} else {
		for statusCode, count := range report.StatusCodeCounts {
			file.WriteString(fmt.Sprintf("  Status %d: %d requests\n", statusCode, count))
		}
	}

	file.WriteString("\n========================================\n")

	return nil
}
