package controlflow

func FirstNegative(nums []int) int {
	for i, v := range nums {
		if v < 0 {
			return i
		}
	}
	return -1
}
