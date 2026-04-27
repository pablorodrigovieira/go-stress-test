package loadtest

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Runner struct {
	client *http.Client
}

func NewRunner(client *http.Client) *Runner {
	return &Runner{client: client}
}

func (r *Runner) Run(ctx context.Context, cfg Config) (Report, error) {
	if r.client == nil {
		return Report{}, fmt.Errorf("http client cannot be nil")
	}

	report := Report{
		TotalRequests:   cfg.Requests,
		StatusCodeCount: make(map[int]int),
	}

	start := time.Now()

	jobs := make(chan struct{}, cfg.Requests)
	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				statusCode, err := r.doRequest(ctx, cfg.URL)

				mu.Lock()
				if err != nil {
					report.ErrorCount++
				} else {
					report.StatusCodeCount[statusCode]++
				}
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	report.TotalDuration = time.Since(start)

	return report, nil
}

func (r *Runner) doRequest(ctx context.Context, targetURL string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}
