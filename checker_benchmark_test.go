package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// BenchmarkCheckURLs compares the original worker pool
// with the errgroup implementation.
func BenchmarkCheckURLs(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	urls := make([]string, 10)
	for i := range urls {
		urls[i] = server.URL
	}

	b.Run("WorkerPool", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			results := CheckURLs(context.Background(), urls, 4)
			if len(results) != len(urls) {
				b.Fatal("incorrect number of results")
			}
		}
	})

	b.Run("ErrGroup", func(b *testing.B) {
		b.ReportAllocs()

		for b.Loop() {
			results := CheckURLsWithErrGroup(context.Background(), urls, 4)
			if len(results) != len(urls) {
				b.Fatal("incorrect number of results")
			}
		}
	})

	fmt.Fprintln(b.Output(), "Benchmark completed")
}
