package stringsrunes

import "unicode"

func ReverseString(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func IsPalindrome(s string) bool {
	var cleaned []rune

	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		cleaned = append(cleaned, unicode.ToLower(r))
	}

	for i, j := 0, len(cleaned)-1; i < j; i, j = i+1, j-1 {
		if cleaned[i] != cleaned[j] {
			return false
		}
	}

	return true
}
