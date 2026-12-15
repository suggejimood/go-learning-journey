package mathx

import "errors"

var ErrEmptyInput = errors.New("boş girdi")

func Sum(nums ...int) int {
	total := 0
	for _, v := range nums {
		total += v
	}
	return total
}

func Average(nums ...int) (float64, error) {
	if len(nums) == 0 {
		return 0, ErrEmptyInput
	}
	return float64(Sum(nums...)) / float64(len(nums)), nil
}
