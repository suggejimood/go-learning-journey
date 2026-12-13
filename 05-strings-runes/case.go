package stringsrunes

import (
	"strings"
	"unicode"
)

func ToUpperTR(s string) string {
	return strings.ToUpperSpecial(unicode.TurkishCase, s)
}
