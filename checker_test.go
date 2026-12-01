package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheck(t *testing.T) {
	// Create a local server that responds successfully.
	successServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer successServer.Close()

	// Create a local server that responds slowly.
	slowServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		},
	))
	defer slowServer.Close()

	// Table-driven test cases.
	tests := []struct {
		name        string
		url         string
		wantStatus  int
		wantError   bool
		wantTimeout bool
	}{
		{
			name:       "successful request",
			url:        successServer.URL,
			wantStatus: http.StatusOK,
		},
		{
			name:      "invalid URL",
			url:       "://invalid-url",
			wantError: true,
		},
		{
			name:        "request timeout",
			url:         slowServer.URL,
			wantError:   true,
			wantTimeout: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Check(context.Background(), tc.url)

			if result.Status != tc.wantStatus {
				t.Errorf(
					"got status %d, want %d",
					result.Status,
					tc.wantStatus,
				)
			}

			if tc.wantError && result.Err == nil {
				t.Fatal("expected an error, got nil")
			}

			if !tc.wantError && result.Err != nil {
				t.Fatalf("unexpected error: %v", result.Err)
			}

			if tc.wantTimeout &&
				!errors.Is(result.Err, context.DeadlineExceeded) {
				t.Errorf("expected timeout error, got %v", result.Err)
			}

			if result.Duration < 0 {
				t.Error("request duration cannot be negative")
			}
		})
	}
}

func TestCheckURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	urls := []string{
		server.URL,
		server.URL,
		server.URL,
		server.URL,
	}

	results := CheckURLs(context.Background(), urls, 2)

	if len(results) != len(urls) {
		t.Fatalf("got %d results, want %d", len(results), len(urls))
	}

	for _, result := range results {
		if result.Err != nil {
			t.Errorf("unexpected error for %s: %v", result.URL, result.Err)
		}

		if result.Status != http.StatusOK {
			t.Errorf("got status %d, want 200", result.Status)
		}
	}
}
func TestCheckURLsWithErrGroup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	urls := []string{
		server.URL,
		server.URL,
		server.URL,
		server.URL,
	}

	results := CheckURLsWithErrGroup(context.Background(), urls, 2)

	if len(results) != len(urls) {
		t.Fatalf("got %d results, want %d", len(results), len(urls))
	}

	for _, result := range results {
		if result.Err != nil {
			t.Errorf("unexpected error for %s: %v", result.URL, result.Err)
		}

		if result.Status != http.StatusOK {
			t.Errorf("got status %d, want 200", result.Status)
		}
	}
}
func TestCheckURLsCancellation(t *testing.T) {
	tests := []struct {
		name  string
		check func(context.Context, []string, int) []Result
	}{
		{
			name:  "worker pool cancellation",
			check: CheckURLs,
		},
		{
			name:  "errgroup cancellation",
			check: CheckURLsWithErrGroup,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requestStarted := make(chan struct{}, 1)

			server := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					requestStarted <- struct{}{}
					<-r.Context().Done()
				},
			))
			defer server.Close()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			resultChannel := make(chan []Result, 1)

			go func() {
				results := tc.check(ctx, []string{server.URL}, 2)
				resultChannel <- results
			}()

			// Wait until the HTTP request has started.
			select {
			case <-requestStarted:
			case <-time.After(2 * time.Second):
				t.Fatal("request did not start")
			}

			// Cancel the request.
			cancel()

			select {
			case results := <-resultChannel:
				if len(results) != 1 {
					t.Fatalf("got %d results, want 1", len(results))
				}

				if !errors.Is(results[0].Err, context.Canceled) {
					t.Errorf("expected cancellation error, got %v",
						results[0].Err)
				}

			case <-time.After(2 * time.Second):
				t.Fatal("URL checker did not stop after cancellation")
			}
		})
	}
}
