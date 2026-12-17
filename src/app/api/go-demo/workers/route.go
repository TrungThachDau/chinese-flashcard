package route

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type result struct {
	Job      int    `json:"job"`
	Worker   int    `json:"worker"`
	Output   string `json:"output"`
	DelayMS  int    `json:"delayMs"`
	Finished int64  `json:"finishedMs"`
}

func boundedInt(raw string, fallback, min, max int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value < min {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}

// GET /api/go-demo/workers?workers=3&jobs=8
func GET(w http.ResponseWriter, r *http.Request) {
	workerCount := boundedInt(r.URL.Query().Get("workers"), 3, 1, 8)
	jobCount := boundedInt(r.URL.Query().Get("jobs"), 8, 1, 20)
	jobs := make(chan int, jobCount)
	results := make(chan result, jobCount)
	startedAt := time.Now()

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for workerID := 1; workerID <= workerCount; workerID++ {
		go func() {
			defer wg.Done()
			for job := range jobs {
				delay := 50 + (job%4)*50
				timer := time.NewTimer(time.Duration(delay) * time.Millisecond)
				select {
				case <-r.Context().Done():
					timer.Stop()
					return
				case <-timer.C:
					results <- result{
						Job:      job,
						Worker:   workerID,
						Output:   "processed-" + strconv.Itoa(job),
						DelayMS:  delay,
						Finished: time.Since(startedAt).Milliseconds(),
					}
				}
			}
		}()
	}

	for job := 1; job <= jobCount; job++ {
		jobs <- job
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	completed := make([]result, 0, jobCount)
	for item := range results {
		completed = append(completed, item)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]any{
		"workers":         workerCount,
		"jobs":            jobCount,
		"elapsedMs":       time.Since(startedAt).Milliseconds(),
		"completionOrder": completed,
	})
}
