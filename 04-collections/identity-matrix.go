package collections

func IdentityMatrix() [3][3]int {
	var result [3][3]int

	for i := range result {
		result[i][i] = 1
	}

	return result
}
