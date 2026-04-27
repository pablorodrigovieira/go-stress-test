package loadtest

import "time"

type Config struct {
	URL         string
	Requests    int
	Concurrency int
}

type Report struct {
	TotalDuration   time.Duration
	TotalRequests   int
	StatusCodeCount map[int]int
	ErrorCount      int
}

func (r Report) SuccessCount() int {
	return r.StatusCodeCount[200]
}
