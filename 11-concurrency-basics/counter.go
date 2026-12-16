package concurrencybasics

import (
	"sync"
	"sync/atomic"
)

func CounterMutex(goroutines, increments int) int {
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		count int
	)

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range increments {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return count
}

func CounterAtomic(goroutines, increments int) int {
	var (
		wg    sync.WaitGroup
		count atomic.Int64
	)

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range increments {
				count.Add(1)
			}
		}()
	}

	wg.Wait()
	return int(count.Load())
}
