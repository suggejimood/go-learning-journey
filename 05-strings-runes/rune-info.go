package stringsrunes

import "unicode/utf8"

func RuneInfo(s string) (bytes, runes int) {
	return len(s), utf8.RuneCountInString(s)
}
