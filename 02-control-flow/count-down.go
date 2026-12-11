package controlflow

func Countdown(n int) []int {
	var result []int

	for n >= 0 {
		result = append(result, n)
		n--
	}

	return result
}
