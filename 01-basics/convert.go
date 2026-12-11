package basics

import (
	"strconv"
)

func TruncateToInt(f float64) int {
	return int(f)
}

func IntToString(i int) string {
	return strconv.Itoa(i)
	// return fmt.Sprintf("%v", i)
}
