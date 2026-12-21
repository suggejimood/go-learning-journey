package controlflow

func Countdown(n int) []int {
	result := make([]int, 0, max(n, 0))

	for i := range n {
		result = append(result, n-i)
	}

	return result
}
