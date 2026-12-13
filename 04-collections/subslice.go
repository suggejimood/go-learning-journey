package collections

func SafeSubSlice(s []int, lo, hi int) []int {
	if lo < 0 || hi > len(s) || lo > hi {
		return nil
	}

	return s[lo:hi:hi]
}
