package concurrencypatterns

import "sync"

type PoolStats struct {
	mu      sync.Mutex
	success int
	failure int
}

func (s *PoolStats) RecordSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.success++
}

func (s *PoolStats) RecordFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failure++
}

func (s *PoolStats) Snapshot() (success, failure int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.success, s.failure
}

func ProcessWithStats(items []string, workers int, fn func(string) (string, error)) ([]string, *PoolStats) {
	stats := &PoolStats{}
	var (
		mu  sync.Mutex
		out []string
	)

	ProcessAll(items, workers, func(item string) string {
		result, err := fn(item)
		if err != nil {
			stats.RecordFailure()
			return ""
		}

		stats.RecordSuccess()
		mu.Lock()
		out = append(out, result)
		mu.Unlock()
		return result
	})

	return out, stats
}
