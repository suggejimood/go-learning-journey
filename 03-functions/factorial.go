package functions

func Factorial(number int) int {
	var result int = 1

	for i := 1; i <= number; i++ {
		result *= i
	}

	return result
}

func FactorialRecursive(n int) int {
	if n <= 1 {
		return 1
	}

	return n * FactorialRecursive(n-1)
}
