package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/pablo/go-expert/technical-challenges/go-stress-test/internal/loadtest"
	"github.com/pablo/go-expert/technical-challenges/go-stress-test/internal/output"
)

func main() {
	targetURL, requests, concurrency := parseFlags()

	if err := validateInput(targetURL, requests, concurrency); err != nil {
		log.Printf("invalid input: %v", err)
		flag.Usage()
		os.Exit(1)
	}

	cfg := loadtest.Config{
		URL:         targetURL,
		Requests:    requests,
		Concurrency: concurrency,
	}

	client := &http.Client{Timeout: 10 * time.Second}
	runner := loadtest.NewRunner(client)

	report, err := runner.Run(context.Background(), cfg)
	if err != nil {
		log.Fatalf("load test failed: %v", err)
	}

	output.PrintReport(os.Stdout, report)
}

func parseFlags() (string, int, int) {
	var targetURL string
	var requests int
	var concurrency int

	flag.StringVar(&targetURL, "url", "", "Target service URL")
	flag.IntVar(&requests, "requests", 0, "Total number of requests")
	flag.IntVar(&concurrency, "concurrency", 0, "Number of concurrent workers")
	flag.Parse()

	return targetURL, requests, concurrency
}

func validateInput(rawURL string, requests, concurrency int) error {
	if rawURL == "" {
		return fmt.Errorf("--url is required")
	}

	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return fmt.Errorf("--url must be a valid absolute URL")
	}

	if requests <= 0 {
		return fmt.Errorf("--requests must be greater than zero")
	}

	if concurrency <= 0 {
		return fmt.Errorf("--concurrency must be greater than zero")
	}

	if concurrency > requests {
		return fmt.Errorf("--concurrency cannot be greater than --requests")
	}

	return nil
}
