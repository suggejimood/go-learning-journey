package controlflow

func FindPair(nums []int, target int) (int, int, bool) {
	seen := make(map[int]int)
	for i, x := range nums {
		if j, ok := seen[target-x]; ok {
			return j, i, true
		}
		seen[x] = i
	}
	return -1, -1, false
}
