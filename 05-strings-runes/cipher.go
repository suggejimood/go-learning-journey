package stringsrunes

import (
	"strings"
	"unicode"
)

const (
	trLower = "abcçdefgğhıijklmnoöprsştuüvyz"
	trUpper = "ABCÇDEFGĞHIİJKLMNOÖPRSŞTUÜVYZ"
)

func Caesar(s string, shift int) string {
	lower, upper := []rune(trLower), []rune(trUpper)
	n := len(lower)
	shift = ((shift % n) + n) % n

	var b strings.Builder
	for _, r := range s {
		if i := indexRune(lower, r); i >= 0 {
			b.WriteRune(lower[(i+shift)%n])
		} else if i := indexRune(upper, r); i >= 0 {
			b.WriteRune(upper[(i+shift)%n])
		} else {
			b.WriteRune(r)
		}
	}

	return b.String()
}

func indexRune(rs []rune, r rune) int {
	for i, x := range rs {
		if x == r {
			return i
		}
	}
	return -1
}

var trToASCII = strings.NewReplacer("ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u")

func Slugify(s string) string {
	s = strings.ToLowerSpecial(unicode.TurkishCase, s)
	s = trToASCII.Replace(s)

	var b strings.Builder
	dash := false

	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}

	return strings.TrimSuffix(b.String(), "-")
}
