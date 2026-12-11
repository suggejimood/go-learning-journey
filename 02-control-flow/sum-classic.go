package controlflow

func SumClassic(n int) int {
	var result int = 0

	for i := 0; i <= n; i++ {
		result += i
	}

	return result
}
