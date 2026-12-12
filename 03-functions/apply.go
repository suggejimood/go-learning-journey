package functions

func Apply(nums []int, f func(int) int) []int {
	result := make([]int, len(nums))

	for i, v := range nums {
		result[i] = f(v)
	}

	return result
}
