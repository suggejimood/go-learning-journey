package functions

import "errors"

func MinMax(nums ...int) (lo, hi int, err error) {
	if len(nums) == 0 {
		return 0, 0, errors.New("yetersiz sayı")
	}

	lo, hi = nums[0], nums[0]

	for _, v := range nums[1:] {
		if v < lo {
			lo = v
		}

		if v > hi {
			hi = v
		}
	}

	return lo, hi, nil
}
