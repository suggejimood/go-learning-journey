package collections

func Double(p *int) bool {
	if p == nil {
		return false
	}

	*p *= 2
	return true
}

func Swap(a, b *int) {
	if a == nil || b == nil {
		return
	}

	*a, *b = *b, *a
}
