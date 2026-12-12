package functions

func Compose(f, g func(int) int) func(int) int {
	return func(x int) int {
		return f(g(x))
	}
}

func Memoize(f func(int) int) func(int) int {
	cache := make(map[int]int)

	return func(x int) int {
		if v, ok := cache[x]; ok {
			return v
		}

		result := f(x)
		cache[x] = result
		return result
	}
}
