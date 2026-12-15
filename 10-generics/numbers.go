package generics

import "cmp"

type Number interface {
	int | int64 | float64
}

func Sum[T Number](nums ...T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return Max(lo, Min(v, hi))
}
