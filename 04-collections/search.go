package collections

func Reverse(s []int) []int {
	result := make([]int, len(s))

	for i, v := range s {
		result[len(s)-1-i] = v
	}

	return result
}

func Contains(s []int, v int) bool {
	return IndexOf(s, v) != -1
}

func IndexOf(s []int, v int) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}

	return -1
}
