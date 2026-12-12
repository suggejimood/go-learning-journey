package functions

func NewCounter() func() int {
	count := 0

	return func() int {
		count++
		return count
	}
}
