package concurrencybasics

import "sync"

func ParallelSquares(nums []int) []int {
	result := make([]int, len(nums))
	var wg sync.WaitGroup

	for i, n := range nums {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result[i] = n * n
		}()
	}

	wg.Wait()
	return result
}
