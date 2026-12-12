package collections

func CapGrowth(n int) []int {
	var s []int
	caps := make([]int, 0, n)

	for i := range n {
		s = append(s, i)
		caps = append(caps, cap(s))
	}

	return caps
}
