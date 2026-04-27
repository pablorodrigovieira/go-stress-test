package output

import (
	"fmt"
	"io"
	"sort"

	"github.com/pablo/go-expert/technical-challenges/go-stress-test/internal/loadtest"
)

func PrintReport(w io.Writer, report loadtest.Report) {
	fmt.Fprintln(w, "=== Load Test Report ===")
	fmt.Fprintf(w, "Total time: %s\n", report.TotalDuration)
	fmt.Fprintf(w, "Total requests: %d\n", report.TotalRequests)
	fmt.Fprintf(w, "Requests with HTTP 200: %d\n", report.SuccessCount())

	fmt.Fprintln(w, "HTTP status distribution:")
	statusCodes := sortedStatusCodes(report.StatusCodeCount)
	for _, statusCode := range statusCodes {
		fmt.Fprintf(w, "- %d: %d\n", statusCode, report.StatusCodeCount[statusCode])
	}

	if report.ErrorCount > 0 {
		fmt.Fprintf(w, "Transport/network failures: %d\n", report.ErrorCount)
	}
}

func sortedStatusCodes(statusCodeCount map[int]int) []int {
	statusCodes := make([]int, 0, len(statusCodeCount))
	for statusCode := range statusCodeCount {
		statusCodes = append(statusCodes, statusCode)
	}

	sort.Ints(statusCodes)
	return statusCodes
}
