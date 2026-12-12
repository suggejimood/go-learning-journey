package functions

import "errors"

func Divide(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("sıfıra bölünme")
	}

	result := float64(a) / float64(b)

	return result, nil
}
