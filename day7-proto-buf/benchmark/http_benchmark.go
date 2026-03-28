package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

var (
	url         = flag.String("url", "http://localhost:9999/api?key=Tom", "URL to benchmark")
	concurrency = flag.Int("c", 10, "Number of concurrent requests")
	requests    = flag.Int("n", 1000, "Total number of requests")
	duration    = flag.Int("d", 0, "Duration in seconds (0 means use -n instead)")
)

type Result struct {
	TotalRequests   int64
	SuccessRequests int64
	FailedRequests  int64
	TotalDuration   time.Duration
	MinDuration     time.Duration
	MaxDuration     time.Duration
	AvgDuration     time.Duration
}

func main() {
	flag.Parse()

	fmt.Printf("Starting HTTP benchmark...\n")
	fmt.Printf("URL: %s\n", *url)
	fmt.Printf("Concurrency: %d\n", *concurrency)
	if *duration > 0 {
		fmt.Printf("Duration: %d seconds\n", *duration)
	} else {
		fmt.Printf("Total requests: %d\n", *requests)
	}
	fmt.Println()

	result := runBenchmark()
	printResult(result)
}

func runBenchmark() *Result {
	var (
		successCount int64
		failedCount  int64
		totalCount   int64
		minDuration  int64 = 1<<63 - 1
		maxDuration  int64
		totalTime    int64
	)

	startTime := time.Now()
	var wg sync.WaitGroup
	sem := make(chan struct{}, *concurrency)

	requestFunc := func() {
		defer wg.Done()
		sem <- struct{}{}
		defer func() { <-sem }()

		reqStart := time.Now()
		resp, err := http.Get(*url)
		reqDuration := time.Since(reqStart)

		atomic.AddInt64(&totalCount, 1)
		atomic.AddInt64(&totalTime, int64(reqDuration))

		// Update min/max duration
		for {
			old := atomic.LoadInt64(&minDuration)
			if int64(reqDuration) >= old {
				break
			}
			if atomic.CompareAndSwapInt64(&minDuration, old, int64(reqDuration)) {
				break
			}
		}
		for {
			old := atomic.LoadInt64(&maxDuration)
			if int64(reqDuration) <= old {
				break
			}
			if atomic.CompareAndSwapInt64(&maxDuration, old, int64(reqDuration)) {
				break
			}
		}

		if err != nil {
			atomic.AddInt64(&failedCount, 1)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			io.Copy(io.Discard, resp.Body)
			atomic.AddInt64(&successCount, 1)
		} else {
			atomic.AddInt64(&failedCount, 1)
		}
	}

	if *duration > 0 {
		// Duration-based benchmark
		deadline := time.Now().Add(time.Duration(*duration) * time.Second)
		for time.Now().Before(deadline) {
			wg.Add(1)
			go requestFunc()
		}
	} else {
		// Request count-based benchmark
		for i := 0; i < *requests; i++ {
			wg.Add(1)
			go requestFunc()
		}
	}

	wg.Wait()
	totalDuration := time.Since(startTime)

	return &Result{
		TotalRequests:   totalCount,
		SuccessRequests: successCount,
		FailedRequests:  failedCount,
		TotalDuration:   totalDuration,
		MinDuration:     time.Duration(minDuration),
		MaxDuration:     time.Duration(maxDuration),
		AvgDuration:     time.Duration(totalTime / totalCount),
	}
}

func printResult(r *Result) {
	fmt.Println("========== Benchmark Results ==========")
	fmt.Printf("Total requests:      %d\n", r.TotalRequests)
	fmt.Printf("Successful requests: %d\n", r.SuccessRequests)
	fmt.Printf("Failed requests:     %d\n", r.FailedRequests)
	fmt.Printf("Total duration:      %v\n", r.TotalDuration)
	fmt.Printf("Requests per second: %.2f\n", float64(r.TotalRequests)/r.TotalDuration.Seconds())
	fmt.Println()
	fmt.Println("Request latency:")
	fmt.Printf("  Min:     %v\n", r.MinDuration)
	fmt.Printf("  Max:     %v\n", r.MaxDuration)
	fmt.Printf("  Average: %v\n", r.AvgDuration)
	fmt.Println("========================================")
}
