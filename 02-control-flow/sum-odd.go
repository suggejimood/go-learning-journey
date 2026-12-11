package controlflow

func SummOdd(nums []int) int {
	result := 0
	
	for _, v := range nums {
		if v%2 == 0 {
			continue
		}
		result += v
	}

	return result
}
