package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// Result stores the outcome of checking one URL.
type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

// Check checks one URL with a 3-second timeout.
func Check(ctx context.Context, url string) Result {
	result := Result{
		URL: url,
	}

	start := time.Now()

	// Create a timeout context for this request.
	requestCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// Create an HTTP GET request.
	req, err := http.NewRequestWithContext(
		requestCtx,
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		result.Err = fmt.Errorf("URL %s: %w", url, err)
		result.Duration = time.Since(start)
		return result
	}

	// Send the request.
	resp, err := http.DefaultClient.Do(req)
	result.Duration = time.Since(start)

	if err != nil {
		if requestCtx.Err() != nil {
			err = requestCtx.Err()
		}

		result.Err = fmt.Errorf("URL %s: %w", url, err)
		return result
	}

	defer resp.Body.Close()

	result.Status = resp.StatusCode

	return result
}

// CheckURLs checks multiple URLs using a fixed number of workers.
// CheckURLs checks multiple URLs using a fixed number of workers.
func CheckURLs(ctx context.Context, urls []string, workerCount int) []Result {
	if workerCount < 1 {
		workerCount = 1
	}

	jobs := make(chan string)
	results := make(chan Result, len(urls))

	var wg sync.WaitGroup

	// Start the workers.
	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case url, ok := <-jobs:
					if !ok {
						return
					}

					// Do not start another request after cancellation.
					if ctx.Err() != nil {
						return
					}

					result := Check(ctx, url)
					results <- result
				}
			}
		}()
	}

	// Send URLs to workers. Stop sending when cancelled.
	go func() {
		defer close(jobs)

		for _, url := range urls {
			select {
			case jobs <- url:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Close results after all workers finish.
	go func() {
		wg.Wait()
		close(results)
	}()

	var allResults []Result

	for result := range results {
		allResults = append(allResults, result)
	}

	return allResults
}

// CheckURLsWithErrGroup checks URLs concurrently using errgroup.SetLimit.
// CheckURLsWithErrGroup checks URLs concurrently using errgroup.SetLimit.
func CheckURLsWithErrGroup(ctx context.Context, urls []string, workerCount int) []Result {
	if workerCount < 1 {
		workerCount = 1
	}

	var results []Result
	var mu sync.Mutex

	group, groupCtx := errgroup.WithContext(ctx)

	// Limit the number of concurrently running goroutines.
	group.SetLimit(workerCount)

	for _, url := range urls {
		// Stop scheduling new checks if the context is cancelled.
		if ctx.Err() != nil {
			break
		}

		url := url

		group.Go(func() error {
			// Do not start a request if cancellation has occurred.
			if groupCtx.Err() != nil {
				return nil
			}

			result := Check(groupCtx, url)

			mu.Lock()
			results = append(results, result)
			mu.Unlock()

			return nil
		})
	}

	// Wait until all started checks have finished.
	_ = group.Wait()

	return results
}
