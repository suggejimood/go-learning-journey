package concurrencypatterns

import "sync"

func LimitConcurrency(tasks []func(), limit int) {
	if limit < 1 {
		limit = 1
	}

	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)
		sem <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			task()
		}()
	}

	wg.Wait()
}
