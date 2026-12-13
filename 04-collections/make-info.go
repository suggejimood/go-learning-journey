package collections

import "fmt"

func MakeInfo(length, capacity int) string {
	if length < 0 || length > capacity {
		return "geçersiz: length negatif olamaz ve capacity'den büyük olamaz"
	}

	slice := make([]int, length, capacity)

	return fmt.Sprintf("len=%d cap=%d %v", len(slice), cap(slice), slice)
}
