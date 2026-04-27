package loadtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunner_Run_ExecutesExactNumberOfRequests(t *testing.T) {
	t.Parallel()

	var calls int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&calls, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	runner := NewRunner(&http.Client{Timeout: 2 * time.Second})

	report, err := runner.Run(context.Background(), Config{
		URL:         server.URL,
		Requests:    100,
		Concurrency: 10,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if report.TotalRequests != 100 {
		t.Fatalf("expected TotalRequests=100, got %d", report.TotalRequests)
	}

	if got := atomic.LoadInt64(&calls); got != 100 {
		t.Fatalf("expected 100 server calls, got %d", got)
	}

	if report.SuccessCount() != 100 {
		t.Fatalf("expected 100 successful responses, got %d", report.SuccessCount())
	}
}

func TestRunner_Run_AggregatesStatusCodes(t *testing.T) {
	t.Parallel()

	var calls int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt64(&calls, 1)
		if current <= 5 {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	runner := NewRunner(&http.Client{Timeout: 2 * time.Second})

	report, err := runner.Run(context.Background(), Config{
		URL:         server.URL,
		Requests:    10,
		Concurrency: 2,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if got := report.StatusCodeCount[http.StatusOK]; got != 5 {
		t.Fatalf("expected 5 responses with status 200, got %d", got)
	}

	if got := report.StatusCodeCount[http.StatusInternalServerError]; got != 5 {
		t.Fatalf("expected 5 responses with status 500, got %d", got)
	}
}
