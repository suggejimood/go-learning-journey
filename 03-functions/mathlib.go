package functions

import (
	"errors"
	"slices"
)

var ErrEmptyInput = errors.New("boş girdi")

func Average(nums ...int) (float64, error) {
	if len(nums) == 0 {
		return 0, ErrEmptyInput
	}

	return float64(Sum(nums...)) / float64(len(nums)), nil
}

func Median(nums ...int) (float64, error) {
	if len(nums) == 0 {
		return 0, ErrEmptyInput
	}

	sorted := slices.Clone(nums)
	slices.Sort(sorted)

	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return float64(sorted[mid]), nil
	}

	return float64(sorted[mid-1]+sorted[mid]) / 2, nil
}

func Mode(nums ...int) (int, error) {
	if len(nums) == 0 {
		return 0, ErrEmptyInput
	}

	counts := make(map[int]int)
	for _, v := range nums {
		counts[v]++
	}

	mode, best := nums[0], 0
	for v, c := range counts {
		if c > best || (c == best && v < mode) {
			mode, best = v, c
		}
	}

	return mode, nil
}

func Power(base, exp int) (int, error) {
	if exp < 0 {
		return 0, errors.New("negatif üs desteklenmiyor")
	}

	if exp == 0 {
		return 1, nil
	}

	rest, _ := Power(base, exp-1)
	return base * rest, nil
}

func GCD(a, b int) int {
	a, b = abs(a), abs(b)

	for b != 0 {
		a, b = b, a%b
	}

	return a
}

func LCM(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}

	return abs(a / GCD(a, b) * b)
}

func IsPrime(n int) bool {
	if n < 2 {
		return false
	}

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}
