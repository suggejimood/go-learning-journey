package collections

func ModifyArray(a [3]int) [3]int {
	a[0] = 100

	return a
}

func ModifyArrayPtr(a *[3]int) {
	a[0] = 100
}
