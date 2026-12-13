package stringsrunes

import "regexp"

var (
	emailRe       = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	trPhoneRe     = regexp.MustCompile(`^(\+90|0)?\s?5\d{2}\s?\d{3}\s?\d{2}\s?\d{2}$`)
	productCodeRe = regexp.MustCompile(`\b[A-Z]\d{3}\b`)
)

func IsValidEmail(s string) bool {
	return emailRe.MatchString(s)
}

func IsValidTRPhone(s string) bool {
	return trPhoneRe.MatchString(s)
}

func FindProductCodes(text string) []string {
	return productCodeRe.FindAllString(text, -1)
}
