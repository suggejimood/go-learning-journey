package functions

func Sum(nums ...int) int {
	var result int

	for _, v := range nums {
		result += v
	}

	return result
}
