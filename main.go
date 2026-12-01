package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"
)

func main() {
	// Define command-line flags.
	filePath := flag.String("file", "urls.txt", "Path to URL input file")
	workerCount := flag.Int("workers", 4, "Number of concurrent workers")

	// Parse the command-line arguments.
	flag.Parse()

	if *workerCount < 1 {
		fmt.Fprintln(os.Stderr, "Error: workers must be at least 1")
		os.Exit(1)
	}

	// Read URLs from the input file.
	file, err := os.Open(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var urls []string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		url := scanner.Text()

		if url != "" {
			urls = append(urls, url)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no URLs found in input file")
		os.Exit(1)
	}

	// Record total execution time.
	start := time.Now()

	// Check all URLs using the worker pool.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	results := CheckURLs(ctx, urls, *workerCount)

	totalDuration := time.Since(start)

	// Count the different result categories.
	up := 0
	down := 0
	timedOut := 0
	cancelled := 0

	// Display individual results.
	for _, result := range results {
		switch {
		case errors.Is(result.Err, context.DeadlineExceeded):
			timedOut++
			fmt.Printf("TIMEOUT  %-35s\n", result.URL)
			fmt.Printf("         %v\n", result.Err)

		case errors.Is(result.Err, context.Canceled):
			cancelled++
			fmt.Printf("CANCELLED  %-35s\n", result.URL)
			fmt.Printf("           %v\n", result.Err)

		case result.Err != nil:
			down++
			fmt.Printf("DOWN     %-35s\n", result.URL)
			fmt.Printf("         %v\n", result.Err)

		default:
			up++
			fmt.Printf("UP       %-35s %v (HTTP %d)\n",
				result.URL, result.Duration.Round(time.Millisecond), result.Status)
		}
	}

	// Display the final summary.
	fmt.Printf("\nChecked %d URLs in %v\n",
		len(results), totalDuration.Round(time.Millisecond))

	fmt.Printf("%d up  |  %d down  |  %d timed out  |  %d cancelled\n",
		up, down, timedOut, cancelled)
}
