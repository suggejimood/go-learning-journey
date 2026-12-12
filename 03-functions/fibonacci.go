package functions

func Fibonacci(n int) int {
	if n <= 0 {
		return 0
	}

	if n == 1 {
		return 1
	}

	return Fibonacci(n-1) + Fibonacci(n-2)
}

func FibonacciMemo(n int) int {
	memo := make(map[int]int)

	var fib func(int) int
	fib = func(k int) int {
		if k <= 0 {
			return 0
		}

		if k == 1 {
			return 1
		}

		if v, ok := memo[k]; ok {
			return v
		}

		result := fib(k-1) + fib(k-2)
		memo[k] = result
		return result
	}

	return fib(n)
}
