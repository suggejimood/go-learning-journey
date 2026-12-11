package controlflow

func SumInfinite(n int) int {
	result := 0
	counter := 0

	for {
		result += counter
		counter++

		if counter > n {
			break
		}
	}

	return result
}
