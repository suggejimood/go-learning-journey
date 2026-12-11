package controlflow

func SumWhile(n int) int {
	result := 0
	counter := 0

	for counter <= n {
		result += counter
		counter++
	}

	return result
}
