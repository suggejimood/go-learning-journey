package concurrencypatterns

import "sync"

func ProcessAll(items []string, workers int, fn func(string) string) []string {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan string)
	results := make(chan string)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for item := range jobs {
				results <- fn(item)
			}
		}()
	}

	go func() {
		for _, item := range items {
			jobs <- item
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]string, 0, len(items))
	for r := range results {
		out = append(out, r)
	}
	return out
}
