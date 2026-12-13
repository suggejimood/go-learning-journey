package collections

import "fmt"

func RemoveAt(s []int, i int) ([]int, error) {
	if i < 0 || i >= len(s) {
		return nil, fmt.Errorf("geçersiz index: %d (uzunluk %d)", i, len(s))
	}

	result := make([]int, 0, len(s)-1)
	result = append(result, s[:i]...)
	result = append(result, s[i+1:]...)

	return result, nil
}
