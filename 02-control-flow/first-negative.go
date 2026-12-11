package controlflow

func FirstNegative(n []int) int {
	var firstNegative int

	for i := 0; i < len(n); i++ {
		if n[i] < 0 {
			firstNegative = n[i]
		}
	}

	return firstNegative
}
