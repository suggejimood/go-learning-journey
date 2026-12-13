package stringsrunes

import (
	"fmt"
	"unicode"
)

func FormatRow(name string, qty int, price float64) string {
	return fmt.Sprintf("%-15s %5d %10.2f", name, qty, price)
}

func CountCategories(s string) (letters, digits, spaces, puncts int) {
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			letters++
		case unicode.IsDigit(r):
			digits++
		case unicode.IsSpace(r):
			spaces++
		case unicode.IsPunct(r):
			puncts++
		}
	}

	return letters, digits, spaces, puncts
}
